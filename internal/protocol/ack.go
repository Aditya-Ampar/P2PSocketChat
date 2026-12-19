package protocol

import (
	"encodings/json"
)

type Ack struct {
	MessageID		string	`json:"message_id"`
	Status			string	`json::"status"`
}
