package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"
)

// oauthFlow carries one browser authorization between the connection attempt
// that needs it and the callback route that completes it. The SDK's handler
// blocks in its fetcher until the user's browser comes back, so the attempt
// runs in the background: the start request gets the authorization URL, the
// callback delivers the code and waits for the outcome.
type oauthFlow struct {
	urlCh  chan string
	codeCh chan authCallback
	done   chan error // outcome of the whole connection, read by the callback
	once   sync.Once
}

type authCallback struct{ code, iss string }

func newFlow() *oauthFlow {
	return &oauthFlow{urlCh: make(chan string, 1), codeCh: make(chan authCallback, 1), done: make(chan error, 1)}
}

func (f *oauthFlow) finish(err error) { f.once.Do(func() { f.done <- err }) }

// fetcher is the auth.AuthorizationCodeFetcher of a server. It swaps the SDK's
// state for one in NeoAgent's `<serverId>::<32 hex>` format, remembers its
// digest, hands the URL to the start request and waits for the callback.
func (m *Manager) fetcher(serverID int64, flow *oauthFlow) auth.AuthorizationCodeFetcher {
	return func(ctx context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
		u, err := url.Parse(args.URL)
		if err != nil {
			return nil, err
		}
		q := u.Query()
		sdkState := q.Get("state")
		ours := newState(serverID)
		if err := m.store.SaveAuthState(ctx, serverID, ours); err != nil {
			return nil, err
		}
		q.Set("state", ours)
		u.RawQuery = q.Encode()
		flow.urlCh <- u.String()
		select {
		case cb := <-flow.codeCh:
			return &auth.AuthorizationResult{Code: cb.code, State: sdkState, Iss: cb.iss}, nil
		case <-ctx.Done():
			return nil, errors.New("OAuth authorization was not completed in time")
		}
	}
}

// oauthHandler builds the SDK handler for a server whose auth type is oauth.
func (m *Manager) oauthHandler(serverID int64, cfg map[string]any, flow *oauthFlow) (*auth.AuthorizationCodeHandler, error) {
	authCfg, _ := cfg["auth"].(map[string]any)
	clientID, _ := authCfg["clientId"].(string)
	hc := &auth.AuthorizationCodeHandlerConfig{
		RedirectURL:              m.redirectURL,
		AuthorizationCodeFetcher: m.fetcher(serverID, flow),
		Client:                   m.httpClient,
	}
	if clientID != "" {
		hc.PreregisteredClient = &oauthex.ClientCredentials{ClientID: clientID}
	} else {
		hc.DynamicClientRegistrationConfig = &auth.DynamicClientRegistrationConfig{Metadata: &oauthex.ClientRegistrationMetadata{
			RedirectURIs: []string{m.redirectURL},
			ClientName:   "NeoAgent",
		}}
	}
	hc.NewTokenSource = func(ctx context.Context, conf *oauth2.Config, tok *oauth2.Token) (oauth2.TokenSource, error) {
		return &savedTokens{m: m, serverID: serverID, conf: conf, src: conf.TokenSource(ctx, tok)}, nil
	}
	if tokens, _ := authCfg["tokens"].(map[string]any); tokens != nil {
		hc.InitialTokenSource = m.storedTokens(serverID, tokens)
	}
	return auth.NewAuthorizationCodeHandler(hc)
}

// savedTokens stores every token its source hands out, with what a refresh
// needs, so a restart does not ask the user to sign in again. Refresh tokens
// often work only once, so the latest one has to be kept.
type savedTokens struct {
	m        *Manager
	serverID int64
	conf     *oauth2.Config

	mu     sync.Mutex
	src    oauth2.TokenSource
	stored *oauth2.Token
}

func (s *savedTokens) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tok, err := s.src.Token()
	if err != nil {
		// A server that forgot this client needs a new sign-in: send the old
		// token, whose refusal starts one.
		var refused *oauth2.RetrieveError
		if s.stored != nil && errors.As(err, &refused) && refused.ErrorCode == "invalid_client" {
			return s.stored, nil
		}
		return nil, err
	}
	if s.stored == nil || s.stored.AccessToken != tok.AccessToken || s.stored.RefreshToken != tok.RefreshToken {
		if err := s.m.store.SaveTokens(context.Background(), s.serverID, tokenRecord(s.conf, tok)); err != nil {
			s.m.log.Error("saving MCP OAuth tokens failed", "server", s.serverID, "error", err)
		} else {
			s.stored = tok
		}
	}
	return tok, nil
}

func tokenRecord(conf *oauth2.Config, tok *oauth2.Token) map[string]any {
	out := map[string]any{"access_token": tok.AccessToken, "token_type": tok.Type(), "token_endpoint": conf.Endpoint.TokenURL,
		"client_id": conf.ClientID, "auth_style": int(conf.Endpoint.AuthStyle)}
	if conf.ClientSecret != "" {
		out["client_secret"] = conf.ClientSecret
	}
	if tok.RefreshToken != "" {
		out["refresh_token"] = tok.RefreshToken
	}
	if !tok.Expiry.IsZero() {
		out["expires_in"] = int64(time.Until(tok.Expiry).Seconds())
		out["expires_at"] = tok.Expiry.UTC().Format(time.RFC3339)
	}
	return out
}

// storedTokens is the token source of a server that was signed in before, or
// nil. Tokens stored without their endpoint work until they expire.
func (m *Manager) storedTokens(serverID int64, tokens map[string]any) oauth2.TokenSource {
	text := func(key string) string { s, _ := tokens[key].(string); return s }
	tok := &oauth2.Token{AccessToken: text("access_token"), RefreshToken: text("refresh_token"), TokenType: text("token_type")}
	if tok.AccessToken == "" {
		return nil
	}
	if text("token_endpoint") == "" {
		return oauth2.StaticTokenSource(tok)
	}
	tok.Expiry, _ = time.Parse(time.RFC3339, text("expires_at"))
	style, _ := tokens["auth_style"].(float64)
	conf := &oauth2.Config{ClientID: text("client_id"), ClientSecret: text("client_secret"),
		Endpoint: oauth2.Endpoint{TokenURL: text("token_endpoint"), AuthStyle: oauth2.AuthStyle(int(style))}}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, m.httpClient)
	return &savedTokens{m: m, serverID: serverID, conf: conf, src: conf.TokenSource(ctx, tok), stored: tok}
}

// FinishOAuth hands the authorization code of a callback to the waiting
// connection and returns once that connection is up (or has failed).
func (m *Manager) FinishOAuth(ctx context.Context, serverID int64, code, iss string) (map[string]any, error) {
	m.mu.Lock()
	srv := m.servers[serverID]
	var flow *oauthFlow
	if srv != nil {
		flow = srv.flow
	}
	m.mu.Unlock()
	if flow == nil {
		return nil, fmt.Errorf("Server %d transport not initialized", serverID)
	}
	select {
	case flow.codeCh <- authCallback{code: code, iss: iss}:
	default:
		return nil, errors.New("OAuth already completed for this server")
	}
	select {
	case err := <-flow.done:
		if err != nil {
			return nil, err
		}
		return map[string]any{"status": "running"}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
