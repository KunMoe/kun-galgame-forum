package app

import (
	"kun-galgame-api/internal/platform/content"
	messageapiv1 "kun-galgame-api/internal/platform/message/apiv1"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
)

func (a *App) newMessageV1() *messageapiv1.Service {
	var messages *msgRepo.MessageRepository
	var chats *msgRepo.ChatRepository
	if a.Pool != nil {
		messages = msgRepo.NewMessageRepository(a.Pool)
		chats = msgRepo.NewChatRepository(a.Pool)
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	var convert *content.Converter
	if a.UserClient != nil {
		convert = a.contentConverter(cdn)
	}
	return messageapiv1.New(messages, chats, a.UserClient, convert, cdn, a.Messages, a.Config != nil && a.Config.Chat.Enabled)
}
