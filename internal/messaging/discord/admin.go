package discord

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// Administer runs a server-management action with the owner's own bot
// (messaging.Administrator): channels, roles, pins, message removal and
// moderation. Discord checks the bot's permissions; what it refuses comes
// back as the error.
func (p *Platform) Administer(_ context.Context, action string, args map[string]any) (any, error) {
	s, err := p.connected()
	if err != nil {
		return nil, err
	}
	a := adminArgs(args)
	audit := []discordgo.RequestOption{}
	if reason := a.str("reason"); reason != "" {
		audit = append(audit, discordgo.WithAuditLogReason(reason))
	}
	switch action {
	case "list_servers":
		guilds, err := s.UserGuilds(200, "", "", false)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, len(guilds))
		for i, g := range guilds {
			out[i] = map[string]any{"id": g.ID, "name": g.Name, "owner": g.Owner}
		}
		return map[string]any{"servers": out}, nil
	case "list_channels":
		server, err := a.need("server_id")
		if err != nil {
			return nil, err
		}
		channels, err := s.GuildChannels(server)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, len(channels))
		for i, ch := range channels {
			out[i] = channelRecord(ch)
		}
		return map[string]any{"channels": out}, nil
	case "list_roles":
		server, err := a.need("server_id")
		if err != nil {
			return nil, err
		}
		roles, err := s.GuildRoles(server)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, len(roles))
		for i, r := range roles {
			out[i] = map[string]any{"id": r.ID, "name": r.Name, "color": fmt.Sprintf("#%06x", r.Color), "position": r.Position, "managed": r.Managed}
		}
		return map[string]any{"roles": out}, nil
	case "list_members":
		server, err := a.need("server_id")
		if err != nil {
			return nil, err
		}
		var members []*discordgo.Member
		if query := a.str("query"); query != "" {
			members, err = s.GuildMembersSearch(server, query, 50)
		} else {
			members, err = s.GuildMembers(server, "", 100)
		}
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, len(members))
		for i, m := range members {
			out[i] = memberRecord(m)
		}
		return map[string]any{"members": out}, nil
	case "list_pins":
		channelID, err := p.messageChannel(s, a)
		if err != nil {
			return nil, err
		}
		pinned, err := s.ChannelMessagesPinned(channelID)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, len(pinned))
		for i, m := range pinned {
			out[i] = map[string]any{"id": m.ID, "author": m.Author.Username, "content": m.Content, "at": m.Timestamp.UTC().Format(time.RFC3339)}
		}
		return map[string]any{"pins": out}, nil

	case "create_channel":
		server, err := a.need("server_id")
		if err != nil {
			return nil, err
		}
		name, err := a.need("name")
		if err != nil {
			return nil, err
		}
		kind, err := channelKind(a.str("kind"))
		if err != nil {
			return nil, err
		}
		ch, err := s.GuildChannelCreateComplex(server, discordgo.GuildChannelCreateData{
			Name: name, Type: kind, Topic: a.str("topic"), ParentID: a.str("category_id"),
		}, audit...)
		if err != nil {
			return nil, err
		}
		return map[string]any{"created": channelRecord(ch)}, nil
	case "edit_channel":
		channelID, err := a.need("channel_id")
		if err != nil {
			return nil, err
		}
		edit := &discordgo.ChannelEdit{Name: a.str("name"), Topic: a.str("topic"), ParentID: a.str("category_id")}
		if edit.Name == "" && edit.Topic == "" && edit.ParentID == "" {
			return nil, errors.New("give a new name, topic or category_id")
		}
		ch, err := s.ChannelEdit(channelID, edit, audit...)
		if err != nil {
			return nil, err
		}
		return map[string]any{"updated": channelRecord(ch)}, nil
	case "delete_channel":
		channelID, err := a.need("channel_id")
		if err != nil {
			return nil, err
		}
		ch, err := s.ChannelDelete(channelID, audit...)
		if err != nil {
			return nil, err
		}
		return map[string]any{"deleted": channelRecord(ch)}, nil
	case "create_role":
		server, err := a.need("server_id")
		if err != nil {
			return nil, err
		}
		name, err := a.need("name")
		if err != nil {
			return nil, err
		}
		params := &discordgo.RoleParams{Name: name}
		if hex := strings.TrimPrefix(a.str("color"), "#"); hex != "" {
			color, err := strconv.ParseInt(hex, 16, 32)
			if err != nil || len(hex) != 6 {
				return nil, fmt.Errorf("color must be a hex color such as #3366ff, not %q", a.str("color"))
			}
			c := int(color)
			params.Color = &c
		}
		role, err := s.GuildRoleCreate(server, params, audit...)
		if err != nil {
			return nil, err
		}
		return map[string]any{"created": map[string]any{"id": role.ID, "name": role.Name}}, nil
	case "delete_role":
		ids, err := a.needAll("server_id", "role_id")
		if err != nil {
			return nil, err
		}
		return done(s.GuildRoleDelete(ids[0], ids[1], audit...))
	case "add_role", "remove_role":
		ids, err := a.needAll("server_id", "user_id", "role_id")
		if err != nil {
			return nil, err
		}
		if action == "add_role" {
			return done(s.GuildMemberRoleAdd(ids[0], ids[1], ids[2], audit...))
		}
		return done(s.GuildMemberRoleRemove(ids[0], ids[1], ids[2], audit...))
	case "pin", "unpin", "delete_message":
		channelID, err := p.messageChannel(s, a)
		if err != nil {
			return nil, err
		}
		messageID, err := a.need("message_id")
		if err != nil {
			return nil, err
		}
		switch action {
		case "pin":
			return done(s.ChannelMessagePin(channelID, messageID, audit...))
		case "unpin":
			return done(s.ChannelMessageUnpin(channelID, messageID, audit...))
		}
		return done(s.ChannelMessageDelete(channelID, messageID, audit...))
	case "timeout":
		ids, err := a.needAll("server_id", "user_id")
		if err != nil {
			return nil, err
		}
		minutes := a.num("minutes")
		if minutes < 0 || minutes > 28*24*60 {
			return nil, errors.New("minutes must be between 1 and 40320 (28 days), or 0 to lift a timeout")
		}
		var until *time.Time
		if minutes > 0 {
			t := time.Now().Add(time.Duration(minutes) * time.Minute)
			until = &t
		}
		return done(s.GuildMemberTimeout(ids[0], ids[1], until, audit...))
	case "kick":
		ids, err := a.needAll("server_id", "user_id")
		if err != nil {
			return nil, err
		}
		return done(s.GuildMemberDelete(ids[0], ids[1], audit...))
	case "ban":
		ids, err := a.needAll("server_id", "user_id")
		if err != nil {
			return nil, err
		}
		days := a.num("delete_message_days")
		if days < 0 || days > 7 {
			return nil, errors.New("delete_message_days must be 0 to 7")
		}
		// Discord takes the history to delete in the body and the reason in
		// the audit log header; discordgo still sends both as query values.
		body := map[string]any{"delete_message_seconds": days * 24 * 60 * 60}
		_, err = s.RequestWithBucketID("PUT", discordgo.EndpointGuildBan(ids[0], ids[1]), body, discordgo.EndpointGuildBan(ids[0], ""), audit...)
		return done(err)
	case "unban":
		ids, err := a.needAll("server_id", "user_id")
		if err != nil {
			return nil, err
		}
		return done(s.GuildBanDelete(ids[0], ids[1], audit...))
	}
	return nil, fmt.Errorf("unknown Discord action %q", action)
}

// messageChannel is the channel a message action names: a channel id or a
// chat id as the messaging tools give it.
func (p *Platform) messageChannel(s *discordgo.Session, a adminArgs) (string, error) {
	id, err := a.need("channel_id")
	if err != nil {
		return "", err
	}
	return p.textChannelID(s, id)
}

func done(err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return map[string]any{"done": true}, nil
}

func channelKind(kind string) (discordgo.ChannelType, error) {
	switch kind {
	case "", "text":
		return discordgo.ChannelTypeGuildText, nil
	case "voice":
		return discordgo.ChannelTypeGuildVoice, nil
	case "category":
		return discordgo.ChannelTypeGuildCategory, nil
	case "announcement":
		return discordgo.ChannelTypeGuildNews, nil
	}
	return 0, fmt.Errorf("kind must be text, voice, category or announcement, not %q", kind)
}

var channelKinds = map[discordgo.ChannelType]string{
	discordgo.ChannelTypeGuildText: "text", discordgo.ChannelTypeGuildVoice: "voice",
	discordgo.ChannelTypeGuildCategory: "category", discordgo.ChannelTypeGuildNews: "announcement",
	discordgo.ChannelTypeGuildStageVoice: "stage", discordgo.ChannelTypeGuildForum: "forum",
}

func channelRecord(ch *discordgo.Channel) map[string]any {
	out := map[string]any{"id": ch.ID, "name": ch.Name, "kind": channelKinds[ch.Type]}
	if out["kind"] == "" {
		out["kind"] = "other"
	}
	if ch.ParentID != "" {
		out["categoryId"] = ch.ParentID
	}
	if ch.Topic != "" {
		out["topic"] = ch.Topic
	}
	return out
}

func memberRecord(m *discordgo.Member) map[string]any {
	out := map[string]any{"roles": m.Roles}
	if m.User != nil {
		out["id"], out["username"], out["bot"] = m.User.ID, m.User.Username, m.User.Bot
	}
	if m.Nick != "" {
		out["nick"] = m.Nick
	}
	if m.CommunicationDisabledUntil != nil && m.CommunicationDisabledUntil.After(time.Now()) {
		out["timedOutUntil"] = m.CommunicationDisabledUntil.UTC().Format(time.RFC3339)
	}
	return out
}

type adminArgs map[string]any

func (a adminArgs) str(key string) string {
	if v, ok := a[key].(string); ok {
		return strings.TrimSpace(v)
	}
	if v, ok := a[key].(float64); ok {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func (a adminArgs) num(key string) int {
	if v, ok := a[key].(float64); ok {
		return int(v)
	}
	n, _ := strconv.Atoi(a.str(key))
	return n
}

func (a adminArgs) need(key string) (string, error) {
	if v := a.str(key); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("%s is required for this action", key)
}

func (a adminArgs) needAll(keys ...string) ([]string, error) {
	out := make([]string, len(keys))
	for i, key := range keys {
		v, err := a.need(key)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}
