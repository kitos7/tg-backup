package internal

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
)

// ConvertDialogToChat converts a gotd/td dialog element to Chat
func ConvertDialogToChat(elem dialogs.Elem) (Chat, error) {
	var chat Chat

	// Extract peer info
	peer := elem.Peer

	switch p := peer.(type) {
	case *tg.InputPeerUser:
		chat.ID = p.UserID
		chat.Type = "user"
		chat.AccessHash = p.AccessHash

		// Find user in the element for additional info
		for _, user := range elem.Entities.Users() {
			if user.ID == p.UserID {
				chat.Title = buildUserTitle(user)
				chat.Username = user.Username
				break
			}
		}

	case *tg.InputPeerChat:
		chat.ID = p.ChatID
		chat.Type = "group"

		// Find chat in the element
		for _, chatObj := range elem.Entities.Chats() {
			if chatObj.ID == p.ChatID {
				chat.Title = chatObj.Title
				chat.MembersCount = chatObj.ParticipantsCount
				break
			}
		}

	case *tg.InputPeerChannel:
		chat.ID = p.ChannelID
		chat.AccessHash = p.AccessHash

		// Find channel in the element
		for _, channel := range elem.Entities.Channels() {
			if channel.ID == p.ChannelID {
				chat.Title = channel.Title

				if channel.Broadcast {
					chat.Type = "channel"
				} else {
					chat.Type = "supergroup"
				}

				chat.Username = channel.Username
				chat.MembersCount = channel.ParticipantsCount

				break
			}
		}

	default:
		return chat, fmt.Errorf("unexpected peer type: %T", peer)
	}

	if chat.Title == "" {
		chat.Title = "Unnamed Chat"
	}

	return chat, nil
}

// ConvertTGMessage converts a Telegram message to new Message structure
func ConvertTGMessage(msgClass *tg.Message, chatID int64) (Message, error) {
	message := Message{
		ID:     msgClass.ID,
		ChatID: chatID,
		Date:   time.Unix(int64(msgClass.Date), 0),
	}

	// Serialize full message to JSON for RawJSON field
	rawJSON, err := json.Marshal(msgClass)
	if err != nil {
		return message, fmt.Errorf("marshal message to JSON: %w", err)
	}
	message.RawJSON = string(rawJSON)

	// Determine message type and populate corresponding fields
	if msgClass.Message != "" {
		// Text message or media with caption
		if msgClass.Media != nil {
			// Media message with caption
			media, msgType := convertMedia(msgClass.Media)
			message.Type = msgType
			message.Media = media
			message.Text = msgClass.Message
			message.Entities = convertEntities(msgClass.Entities)
		} else {
			// Pure text message
			message.Type = "text"
			message.Text = msgClass.Message
			message.Entities = convertEntities(msgClass.Entities)
		}
	} else if msgClass.Media != nil {
		// Media message without caption
		media, msgType := convertMedia(msgClass.Media)
		message.Type = msgType
		message.Media = media
	} else {
		// Empty or unknown message
		message.Type = "unknown"
	}

	return message, nil
}

// convertMedia converts tg.MessageMediaClass to Media and determines message type
func convertMedia(media tg.MessageMediaClass) (*Media, string) {
	switch m := media.(type) {
	case *tg.MessageMediaPhoto:
		return convertPhotoMedia(m), "photo"

	case *tg.MessageMediaDocument:
		// Document can be video, audio, voice, sticker, video_note, or generic document
		if doc, ok := m.Document.(*tg.Document); ok {
			return convertDocumentMedia(doc)
		}
		return &Media{Type: "document"}, "document"

	default:
		// Unknown media type
		return &Media{Type: "unknown"}, "unknown"
	}
}

// convertPhotoMedia converts photo media
func convertPhotoMedia(media *tg.MessageMediaPhoto) *Media {
	photo, ok := media.Photo.(*tg.Photo)
	if !ok {
		return &Media{Type: "photo"}
	}

	m := &Media{
		Type:          "photo",
		FileID:        fmt.Sprintf("%d", photo.ID),
		AccessHash:    photo.AccessHash,
		FileReference: photo.FileReference,
	}

	// Find largest photo size
	var largestSize *tg.PhotoSize
	for _, size := range photo.Sizes {
		if ps, ok := size.(*tg.PhotoSize); ok {
			if largestSize == nil || ps.Size > largestSize.Size {
				largestSize = ps
			}
		}
	}

	if largestSize != nil {
		m.Width = largestSize.W
		m.Height = largestSize.H
		m.FileSize = int64(largestSize.Size)
	}

	return m
}

// convertDocumentMedia converts document media (video, audio, voice, sticker, video_note, document)
func convertDocumentMedia(doc *tg.Document) (*Media, string) {
	m := &Media{
		FileID:        fmt.Sprintf("%d", doc.ID),
		AccessHash:    doc.AccessHash,
		FileReference: doc.FileReference,
		FileSize:      doc.Size,
		MimeType:      doc.MimeType,
	}

	// Determine specific document type based on attributes
	msgType := "document"
	for _, attr := range doc.Attributes {
		switch a := attr.(type) {
		case *tg.DocumentAttributeVideo:
			msgType = "video"
			m.Type = "video"
			m.Width = a.W
			m.Height = a.H
			m.Duration = int(a.Duration)
			if a.RoundMessage {
				msgType = "video_note"
				m.Type = "video_note"
			}

		case *tg.DocumentAttributeAudio:
			if a.Voice {
				msgType = "voice"
				m.Type = "voice"
			} else {
				msgType = "audio"
				m.Type = "audio"
			}
			m.Duration = int(a.Duration)

		case *tg.DocumentAttributeSticker:
			msgType = "sticker"
			m.Type = "sticker"

		case *tg.DocumentAttributeFilename:
			m.FileName = a.FileName

		case *tg.DocumentAttributeImageSize:
			m.Width = a.W
			m.Height = a.H
		}
	}

	if m.Type == "" {
		m.Type = msgType
	}

	return m, msgType
}

// convertEntities converts tg.MessageEntity to MessageEntity
func convertEntities(entities []tg.MessageEntityClass) []MessageEntity {
	if len(entities) == 0 {
		return nil
	}

	result := make([]MessageEntity, 0, len(entities))
	for _, entity := range entities {
		var e MessageEntity

		switch ent := entity.(type) {
		case *tg.MessageEntityTextURL:
			e = MessageEntity{
				Type:   "text_link",
				Offset: ent.Offset,
				Length: ent.Length,
				URL:    ent.URL,
			}
		case *tg.MessageEntityURL:
			e = MessageEntity{
				Type:   "url",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityBold:
			e = MessageEntity{
				Type:   "bold",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityItalic:
			e = MessageEntity{
				Type:   "italic",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityCode:
			e = MessageEntity{
				Type:   "code",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityPre:
			e = MessageEntity{
				Type:   "pre",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityMention:
			e = MessageEntity{
				Type:   "mention",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityHashtag:
			e = MessageEntity{
				Type:   "hashtag",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityEmail:
			e = MessageEntity{
				Type:   "email",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		case *tg.MessageEntityPhone:
			e = MessageEntity{
				Type:   "phone",
				Offset: ent.Offset,
				Length: ent.Length,
			}
		default:
			continue // Skip unknown entity types
		}

		result = append(result, e)
	}
	return result
}

// convertServiceMessage converts service message action
func convertServiceMessage(action tg.MessageActionClass) *ServiceInfo {
	var service ServiceInfo

	switch a := action.(type) {
	case *tg.MessageActionChatAddUser:
		service.Action = "user_joined"
		data, _ := json.Marshal(map[string]interface{}{"user_ids": a.Users})
		service.Data = string(data)

	case *tg.MessageActionChatDeleteUser:
		service.Action = "user_left"
		data, _ := json.Marshal(map[string]interface{}{"user_id": a.UserID})
		service.Data = string(data)

	case *tg.MessageActionChatJoinedByLink:
		service.Action = "user_joined_by_link"

	case *tg.MessageActionChatCreate:
		service.Action = "chat_created"
		data, _ := json.Marshal(map[string]interface{}{
			"title": a.Title,
			"users": a.Users,
		})
		service.Data = string(data)

	case *tg.MessageActionChatEditTitle:
		service.Action = "title_changed"
		data, _ := json.Marshal(map[string]interface{}{"title": a.Title})
		service.Data = string(data)

	case *tg.MessageActionChatEditPhoto:
		service.Action = "photo_changed"

	case *tg.MessageActionChatDeletePhoto:
		service.Action = "photo_deleted"

	default:
		service.Action = "unknown"
	}

	return &service
}

// buildUserTitle creates a display title for a user
func buildUserTitle(user *tg.User) string {
	if user.FirstName != "" {
		title := user.FirstName
		if user.LastName != "" {
			title += " " + user.LastName
		}
		return title
	}

	if user.Username != "" {
		return "@" + user.Username
	}

	return fmt.Sprintf("User %d", user.ID)
}

// BuildInputPeer creates an InputPeer from chat ID and type
func BuildInputPeer(chatID int64, chatType string, accessHash int64) (tg.InputPeerClass, error) {
	switch chatType {
	case "user":
		return &tg.InputPeerUser{
			UserID:     chatID,
			AccessHash: accessHash,
		}, nil

	case "group":
		return &tg.InputPeerChat{
			ChatID: chatID,
		}, nil

	case "channel", "supergroup":
		return &tg.InputPeerChannel{
			ChannelID:  chatID,
			AccessHash: accessHash,
		}, nil

	default:
		return nil, fmt.Errorf("unknown chat type: %s", chatType)
	}
}

// Internal types used by converters

type Chat struct {
	ID           int64
	Type         string
	Title        string
	Username     string
	MembersCount int
	AccessHash   int64
}

type Message struct {
	ID       int
	ChatID   int64
	Date     time.Time
	Type     string
	Text     string
	Entities []MessageEntity
	Media    *Media
	Service  *ServiceInfo
	RawJSON  string
}

type MessageEntity struct {
	Type   string
	Offset int
	Length int
	URL    string
}

type Media struct {
	Type          string
	FileID        string
	AccessHash    int64
	FileReference []byte
	FileSize      int64
	FileName      string
	MimeType      string
	Width         int
	Height        int
	Duration      int
	ThumbnailURL  string
}

type ServiceInfo struct {
	Action string
	Data   string
}
