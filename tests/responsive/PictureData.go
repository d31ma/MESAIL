//go:build responsive

package responsive

import "slices"

type shot = map[string]any

type PictureData struct {
	Clock PictureClock
}

func (data PictureData) Profile() AppProfile {
	profile := WebProfile()
	profile.DataAnswers["GET /api/v1/channels"] = data.channels()
	profile.DataAnswers["GET /api/v1/messaging/conversations"] = shot{"nextCursor": "", "items": data.conversations()}
	profile.DataAnswers["GET /api/v1/messaging/conversations/c-design/messages"] = shot{"nextCursor": "", "items": data.newestFirst(data.designMessages())}
	profile.DataAnswers["GET /api/v1/messaging/conversations/c-design/messages?threadRootId=m1"] = shot{"nextCursor": "", "items": data.newestFirst(data.threadReplies())}
	profile.DataAnswers["GET /api/v1/messaging/conversations/c-invoice/messages"] = shot{"nextCursor": "", "items": data.newestFirst(data.emailMessages())}
	profile.DataAnswers["GET /api/v1/messaging/messages/m1"] = data.designMessages()[0]
	profile.DataAnswers["GET /api/v1/notify/notifications"] = shot{"nextCursor": "", "items": []any{}}
	profile.DataAnswers["GET /api/v1/realtime/presence"] = shot{"items": []any{}}
	profile.DataAnswers["PUT /api/v1/messaging/conversations/c-design/read"] = nil
	profile.DataAnswers["PUT /api/v1/messaging/conversations/c-invoice/read"] = nil
	return profile
}

func (PictureData) newestFirst(items []any) []any {
	slices.Reverse(items)
	return items
}

func (PictureData) channels() []any {
	channel := func(id string, name string, visibility string, conversation string) shot {
		return shot{"channelId": id, "name": name, "visibility": visibility, "archived": false, "conversationId": conversation}
	}
	return []any{channel("ch1", "design-review", "public", "c-design"), channel("ch2", "general", "public", "c-general"), channel("ch3", "finance", "private", "c-finance")}
}

func (data PictureData) conversations() []any {
	return []any{
		data.summary("c-design", "channel", "design-review", 2, 1, 12),
		data.summary("c-general", "channel", "general", 0, 0, 500),
		data.summary("c-finance", "channel", "finance", 5, 0, 800),
		data.summary("c-ben", "direct", "Ben Okafor", 1, 0, 30),
		data.summary("c-mia", "direct", "Mia Chen", 0, 0, 900),
		data.summary("c-invoice", "email", "Quarterly invoice", 0, 0, 240),
	}
}

func (data PictureData) summary(id string, kind string, title string, unread int, mentions int, minutesAgo int) shot {
	return shot{"conversationId": id, "kind": kind, "title": title, "hasExternal": kind == "email", "unreadCount": unread, "mentionCount": mentions, "lastMessageAt": data.Clock.Before(minutesAgo)}
}

func (data PictureData) designMessages() []any {
	ana, ben, plain := data.ana(), data.ben(), data.member("member-nn", "no.name@example.com", "")
	kim := data.outsider("kim@partner.test", "Kim Partner")
	return []any{
		data.with(data.message("m1", "c-design", ben, 190, "Here are the two drafts for the sign-in screen. Please look before Friday."), shot{
			"attachments": []any{
				data.file("f1", "sign-in-draft-v2.pdf", "application/pdf", 482113),
				data.file("f2", "a-very-long-file-name-for-the-mobile-layout-comparison-final-final.png", "image/png", 1883004),
			},
			"replyCount": 2, "lastReplyAt": data.Clock.Before(60), "reactions": shot{"thumbsup": 2}, "myReactions": []any{"thumbsup"},
		}),
		data.with(data.message("m2", "c-design", ana, 170, "Thanks Ben. I will read both this afternoon."), shot{
			"deliveries": []any{data.delivery("ben@example.com", "chat", "read")},
		}),
		data.message("m3", "c-design", plain, 150, "I added a note about the contrast of the second draft."),
		data.with(data.message("m4", "c-design", ana, 120, "Sharing the summary by email as well."), shot{
			"email":      data.email("Sign-in drafts", "ana@example.com", "kim@partner.test"),
			"deliveries": []any{data.delivery("kim@partner.test", "email", "delivered")},
		}),
		data.with(data.message("m5", "c-design", kim, 90, "Received. The second draft reads better to us."), shot{
			"email": data.email("Re: Sign-in drafts", "kim@partner.test", "ana@example.com"),
		}),
		data.with(data.message("m6", "c-design", ana, 45, "I will send the final version tomorrow."), shot{
			"deliveries": []any{data.delivery("ben@example.com", "chat", "delivered"), data.delivery("no.name@example.com", "chat", "delivered")},
		}),
		data.message("m7", "c-design", ben, 20, "One more thing: the button label should say Sign in, not Log in."),
		data.message("m8", "c-design", ben, 12, "@ana@example.com can you confirm?"),
	}
}

func (data PictureData) threadReplies() []any {
	return []any{
		data.with(data.message("r1", "c-design", data.ana(), 80, "My comments are in the attached file."), shot{
			"threadRootId": "m1", "attachments": []any{data.file("f3", "comments.docx", "application/msword", 22810)},
			"deliveries": []any{data.delivery("ben@example.com", "chat", "read")},
		}),
		data.with(data.message("r2", "c-design", data.ben(), 60, "Great, I will fold them in."), shot{"threadRootId": "m1"}),
	}
}

func (data PictureData) emailMessages() []any {
	supplier := data.outsider("billing@supplier.test", "Supplier Billing")
	return []any{
		data.with(data.message("e1", "c-invoice", supplier, 300, "Please find the invoice for this quarter attached."), shot{
			"email":       data.email("Quarterly invoice", "billing@supplier.test", "ana@example.com"),
			"attachments": []any{data.file("f4", "invoice-Q4.pdf", "application/pdf", 96440)},
		}),
		data.with(data.message("e2", "c-invoice", data.ana(), 240, "Thank you, we received it."), shot{
			"email":      data.email("Re: Quarterly invoice", "ana@example.com", "billing@supplier.test"),
			"deliveries": []any{data.delivery("billing@supplier.test", "email", "failed")},
		}),
	}
}

func (data PictureData) ana() shot {
	return data.member("member-example.com", "ana@example.com", "Ana Lima")
}

func (data PictureData) ben() shot {
	return data.member("member-ben", "ben@example.com", "Ben Okafor")
}

func (PictureData) member(id string, address string, name string) shot {
	return shot{"kind": "member", "memberId": id, "address": address, "displayName": name}
}

func (PictureData) outsider(address string, name string) shot {
	return shot{"kind": "external", "address": address, "displayName": name}
}

func (PictureData) file(id string, name string, media string, size int) shot {
	return shot{"attachmentId": id, "fileName": name, "mediaType": media, "size": size}
}

func (data PictureData) message(id string, conversation string, author shot, minutesAgo int, text string) shot {
	return shot{
		"messageId": id, "conversationId": conversation, "author": author, "body": text, "bodyFormat": "plain",
		"blocks":      []any{shot{"kind": "paragraph", "spans": []any{shot{"text": text}}, "cells": []any{}}},
		"attachments": []any{}, "reactions": shot{}, "myReactions": []any{}, "replyCount": 0,
		"createdAt": data.Clock.Before(minutesAgo), "deliveries": []any{},
	}
}

func (PictureData) with(message shot, values shot) shot {
	for key, value := range values {
		message[key] = value
	}
	return message
}

func (PictureData) delivery(recipient string, channel string, status string) shot {
	return shot{"recipient": recipient, "channel": channel, "status": status}
}

func (PictureData) email(subject string, from string, to string) shot {
	return shot{"subject": subject, "from": from, "to": []any{to}, "cc": []any{}, "suspicious": false, "authResults": shot{}}
}
