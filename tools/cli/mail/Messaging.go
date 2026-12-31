package mail

import (
	"net/http"
	"net/url"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Messaging struct {
	Client server.Client
}

func (Messaging) Open(environment session.Environment, request command.Request) (Messaging, error) {
	flag := request.Flags[command.GlobalFlags{}.Server().Name]
	client, err := session.Access{Environment: environment}.Client(flag)
	return Messaging{Client: client}, err
}

func (messaging Messaging) Conversations(selection server.Selection) (server.Page[Conversation], error) {
	call := messaging.call(http.MethodGet, messaging.conversations())
	return server.Listing[Conversation]{Client: messaging.Client, Call: call}.Read(selection)
}

func (messaging Messaging) Replies(root Message, selection server.Selection) (server.Page[Message], error) {
	call := messaging.call(http.MethodGet, messaging.conversations(), root.ConversationID, messaging.messages())
	call.Query = url.Values{"threadRootId": {root.MessageID}}
	return server.Listing[Message]{Client: messaging.Client, Call: call}.Read(selection)
}

func (messaging Messaging) Messages(conversation string, selection server.Selection) (server.Page[Message], error) {
	call := messaging.call(http.MethodGet, messaging.conversations(), conversation, messaging.messages())
	return server.Listing[Message]{Client: messaging.Client, Call: call}.Read(selection)
}

func (messaging Messaging) Message(id string) (Message, error) {
	message := Message{}
	err := messaging.Client.Send(messaging.call(http.MethodGet, messaging.messages(), id), &message)
	return message, err
}

func (messaging Messaging) Root(message Message) (Message, error) {
	return messaging.rootOf(message)
}

func (messaging Messaging) MarkRead(conversation string, message string) error {
	call := messaging.call(http.MethodPut, messaging.conversations(), conversation, "read")
	call.Body = ReadRequest{MessageID: message}
	return messaging.Client.Send(call, nil)
}

func (messaging Messaging) rootOf(message Message) (Message, error) {
	if message.ThreadRootID == "" {
		return message, nil
	}
	return messaging.Message(message.ThreadRootID)
}

func (Messaging) conversations() string {
	return "conversations"
}

func (Messaging) messages() string {
	return "messages"
}

func (Messaging) call(method string, further ...string) server.Call {
	return server.Call{Method: method, Segments: append([]string{"messaging"}, further...)}
}
