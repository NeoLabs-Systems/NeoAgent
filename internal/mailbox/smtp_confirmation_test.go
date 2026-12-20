package mailbox

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestSMTPDoesNotReportFailureAfterMessageIsAccepted(t *testing.T) {
	for _, c := range []struct {
		name, reply string
		wantFailure bool
	}{
		{"accepted", "250 queued", false},
		{"rejected", "550 message refused", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			deadline := time.Now().Add(2 * time.Second)
			client.SetDeadline(deadline)
			server.SetDeadline(deadline)

			oldDial := Dial
			Dial = func(context.Context, Server) (net.Conn, error) { return client, nil }
			t.Cleanup(func() { Dial = oldDial })
			served := make(chan error, 1)
			go func() {
				defer server.Close()
				r := bufio.NewReader(server)
				write := func(reply string) error {
					_, err := fmt.Fprint(server, reply+"\r\n")
					return err
				}
				err := func() error {
					if err := write("220 test greeting"); err != nil {
						return err
					}
					for _, step := range [][2]string{
						{"EHLO ", "250-test greeting\r\n250 AUTH LOGIN"},
						{"AUTH LOGIN", "334 VXNlcm5hbWU6"},
						{"", "334 UGFzc3dvcmQ6"},
						{"", "235 authenticated"},
						{"MAIL FROM:", "250 accepted"},
						{"RCPT TO:", "250 accepted"},
						{"DATA", "354 end with a dot"},
					} {
						line, err := r.ReadString('\n')
						if err != nil {
							return err
						}
						if !strings.HasPrefix(line, step[0]) {
							return fmt.Errorf("expected SMTP step %s", step[0])
						}
						if err := write(step[1]); err != nil {
							return err
						}
					}
					for {
						line, err := r.ReadString('\n')
						if err != nil {
							return err
						}
						if line == ".\r\n" {
							break
						}
					}
					// This fake server confirms or rejects DATA then immediately
					// closes, without a later response to QUIT.
					return write(c.reply)
				}()
				served <- err
			}()
			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			defer cancel()
			err := SendSMTP(ctx, Account{
				Username: "fixture", Password: "fixture",
				SMTP: Server{Host: "smtp.invalid", Port: 465, Secure: true},
			}, "sender@example.invalid", []string{"recipient@example.invalid"}, []byte("Subject: Test\r\n\r\nFixture body"))
			if serveErr := <-served; serveErr != nil {
				t.Fatal(serveErr)
			}
			if (err != nil) != c.wantFailure {
				t.Fatalf("DATA result %q, send returned %v", c.reply, err)
			}
		})
	}
}
