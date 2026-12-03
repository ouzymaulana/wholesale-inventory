package platform

import (
	"errors"
	"mime"
	"net/smtp"
	"strings"
)

// Mailer sends plain-text email over SMTP. Locally that is Mailpit on
// localhost:1025, which needs no login and shows every email at localhost:8025.
type Mailer struct {
	Addr string // host:port of the SMTP server
	From string
}

// Send delivers one email. A newline in to or subject would let an attacker
// add their own headers (header injection), so it is refused.
func (m Mailer) Send(to, subject, body string) error {
	if strings.ContainsAny(to+subject, "\r\n") {
		return errors.New("mail: newline in recipient or subject")
	}
	msg := "From: " + m.From + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" + body
	// ponytail: no SMTP auth; add smtp.PlainAuth when a real mail provider replaces Mailpit.
	return smtp.SendMail(m.Addr, nil, m.From, []string{to}, []byte(msg))
}
