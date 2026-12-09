package discord

import (
	"fmt"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/commands"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/bwmarrin/discordgo"
)

// commandDefinitions is the Discord presentation of the shared command
// specs: one native command per name, aliases included.
var commandDefinitions = func() []*discordgo.ApplicationCommand {
	var out []*discordgo.ApplicationCommand
	for _, spec := range commands.Specs {
		var options []*discordgo.ApplicationCommandOption
		for _, arg := range spec.Args {
			option := &discordgo.ApplicationCommandOption{Type: discordgo.ApplicationCommandOptionString, Name: arg.Name, Description: sentence(arg.Description)}
			for _, choice := range arg.Choices {
				option.Choices = append(option.Choices, &discordgo.ApplicationCommandOptionChoice{Name: sentence(choice), Value: choice})
			}
			options = append(options, option)
		}
		for _, name := range append([]string{spec.Name}, spec.Aliases...) {
			out = append(out, &discordgo.ApplicationCommand{Name: name, Description: sentence(spec.Description), Options: options})
		}
	}
	return out
}()

// sentence capitalises the first letter, as Discord shows descriptions.
func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (p *Platform) registerCommands(s *discordgo.Session) error {
	if s.State.User == nil {
		return fmt.Errorf("Discord bot identity is unavailable")
	}
	for _, command := range commandDefinitions {
		if _, err := s.ApplicationCommandCreate(s.State.User.ID, "", command); err != nil {
			return fmt.Errorf("register /%s: %w", command.Name, err)
		}
	}
	return nil
}

func (p *Platform) onCommand(s *discordgo.Session, event *discordgo.InteractionCreate) {
	if event.Type != discordgo.InteractionApplicationCommand {
		return
	}
	i := event.Interaction
	data := i.ApplicationCommandData()
	known := false
	for _, command := range commandDefinitions {
		if command.Name == data.Name {
			known = true
			break
		}
	}
	if !known {
		return
	}
	user := i.User
	if i.Member != nil && i.Member.User != nil {
		user = i.Member.User
	}
	if user == nil || user.Bot {
		return
	}
	isDM := i.GuildID == ""
	chatID := i.ChannelID
	if isDM {
		chatID = dmPrefix + user.ID
	}
	access := messaging.AccessContext{Platform: name, SenderID: user.ID, ChatID: chatID, IsDirect: isDM, IsShared: !isDM, ServerID: i.GuildID, RoleIDs: roleIDs(i.Member), WasMentioned: true}
	if !isDM {
		access.GroupID, access.ChannelID = i.ChannelID, i.ChannelID
	}
	allowed := p.guard.Check(access, messaging.BlockedOptions{SenderName: user.Username}).Allowed
	response := "Command received. The response will appear in this chat."
	if !allowed {
		response = "You do not have access to this command."
	}
	if err := s.InteractionRespond(i, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Content: response, Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
		p.log.Error("Discord command acknowledgement failed", "error", err)
		return
	}
	if !allowed {
		return
	}
	content := "/" + data.Name
	if data.Name == "tasks" && len(data.Options) > 0 {
		content += " " + strings.TrimSpace(data.Options[0].StringValue())
	}
	in := messaging.Inbound{Platform: name, ChatID: chatID, MessageID: i.ID, Sender: user.ID, SenderName: first(user.GlobalName, user.Username, user.ID), SenderDisplayName: first(user.GlobalName, user.Username, user.ID), SenderUsername: user.Username, SenderTag: user.String(), Content: content, IsGroup: !isDM, WasMentioned: true, ServerID: i.GuildID, GuildID: i.GuildID, RoleIDs: roleIDs(i.Member), Timestamp: isoTime(time.Now()), EventType: messaging.EventTypeCommand}
	if !isDM {
		in.GroupID, in.ChannelID = i.ChannelID, i.ChannelID
	}
	p.ev.Message(in)
}
