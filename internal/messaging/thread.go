package messaging

import "strings"

// threadMark separates a chat from a thread in it. No platform uses it in an id.
const threadMark = ":thread:"

// ThreadChatID is the chat id of a thread inside a chat: a Slack thread, a
// Telegram forum topic. A thread is a conversation of its own, so history,
// queue and replies go by this id, while whatever is set for the whole channel
// or group goes by the chat SplitThread returns. Platforms whose threads
// already have chat ids of their own (Discord, GitHub) do not use it.
func ThreadChatID(chatID, thread string) string { return chatID + threadMark + thread }

// SplitThread is the chat of a chat id and the thread in it, which is empty for
// the chat itself.
func SplitThread(chatID string) (chat, thread string) {
	chat, thread, _ = strings.Cut(chatID, threadMark)
	return chat, thread
}
