package protocol

import (
	"errors"
	"fmt"
	"strings"
	"encoded/json"
)

const MaxMessageSize = 64*1024

type Message struct {
	ID					string		`json:"id"`
	Username		string		`json:"username"`
	Content			string		`json:"content"`
}

func (m Message) Validate() error {
	
	if strings.TrimSpace(m.ID) == "" {
		return errors.New("empty Message ID")
	}
		
	if strings.TrimSpace(m.Username) == "" {
		return errors.New("empty Username")
	}

	if strings.TrimSpace(m.Content) == "" {
		return errors.New("empty Message")
	}

	return nil
}

