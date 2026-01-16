package models

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"time"
)

type User struct {
	ID             int64
	Username       string
	CustomerNumber string
	ContactID      string
	PubKeyEd       []byte
	PrivKeyEd      []byte
	PubKeyX        []byte
	PrivKeyX       []byte
	Theme          string
	DisplayName    string
	ProfilePicture []byte
}

func (u *User) PFP() template.URL {
	if len(u.ProfilePicture) == 0 {
		initial := "?"
		if len(u.DisplayName) > 0 {
			initial = string(u.DisplayName[0])
		} else if len(u.Username) > 0 {
			initial = string(u.Username[0])
		}
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect width="100" height="100" fill="#555"/><text x="50" y="65" font-family="sans-serif" font-size="50" text-anchor="middle" fill="#fff">%s</text></svg>`, initial)
		return template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg)))
	}
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(u.ProfilePicture))
}

type Message struct {
	ID         int64
	SenderID   int64
	ReceiverID int64
	Content    []byte
	Nonce      []byte
	Signature  []byte
	MsgType    string
	GroupID    *int64
	ChannelID  *int64
	CreatedAt  time.Time
}

type Contact struct {
	UserID    int64
	ContactID int64
	Status    string
}

type Group struct {
	ID   int64
	Name string
}

type Server struct {
	ID          int64
	Name        string
	OwnerID     int64
	InviteCode  string
	MemberCount int
}

type Channel struct {
	ID       int64
	ServerID int64
	Name     string
}
