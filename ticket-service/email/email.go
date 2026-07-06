package email

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strings"
)

type Sender struct {
	host       string
	port       string
	username   string
	password   string
	from       string
	to         string
	baseURL    string
	originator string
}

func NewSender(host, port, username, password, from, to, baseURL, originator string) *Sender {
	return &Sender{
		host:       host,
		port:       port,
		username:   username,
		password:   password,
		from:       from,
		to:         to,
		baseURL:    baseURL,
		originator: originator,
	}
}

// Validate dials the SMTP server and authenticates to confirm credentials work.
func (s *Sender) Validate() error {
	client, err := s.connect()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Quit()
}

func (s *Sender) SendBookingConfirmation(bookingID, source, destination, travelDate, ticketType string, seatsBooked int, totalPrice float64, userEmail string) error {
	to := s.to
	subject := fmt.Sprintf("Booking Confirmation - %s", bookingID)

	var msg string

	// Build actionable card if originator and baseURL are configured
	if s.originator != "" && s.baseURL != "" {
		cardJSON := BuildConfirmedCard(bookingID, source, destination, travelDate, ticketType,
			seatsBooked, totalPrice, userEmail, s.baseURL, s.originator)
		htmlBody := BuildHTMLBody(bookingID, cardJSON)
		msg = buildMIMEMessage(s.from, to, subject, htmlBody)
		log.Printf("[email] Sending actionable card email to %s for booking %s", to, bookingID)
	} else {
		// Fallback to plain text email
		plainBody := fmt.Sprintf(
			"Your ticket has been booked!\n\n"+
				"Booking ID: %s\n"+
				"Route: %s → %s\n"+
				"Travel Date: %s\n"+
				"Ticket Type: %s\n"+
				"Seats: %d\n"+
				"Total Price: $%.2f\n\n"+
				"Thank you for booking with us!",
			bookingID, source, destination, travelDate, ticketType, seatsBooked, totalPrice)
		msg = buildMIMEMessage(s.from, to, subject, plainBody)
		log.Printf("[email] Sending plain text email to %s for booking %s (no actionable card config)", to, bookingID)
	}

	client, err := s.connect()
	if err != nil {
		return fmt.Errorf("smtp connect: %w", err)
	}
	defer client.Close()

	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("open data: %w", err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("write body: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("close data: %w", err)
	}

	return client.Quit()
}

// buildMIMEMessage formats a minimal RFC 2822 email with an HTML body.
func buildMIMEMessage(from, to, subject, body string) string {
	return fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"utf-8\"\r\n\r\n%s",
		from, to, subject, body)
}

// connect dials the SMTP server, upgrades to TLS, and authenticates using LOGIN auth.
// Caller must close the returned client.
func (s *Sender) connect() (*smtp.Client, error) {
	addr := net.JoinHostPort(s.host, s.port)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("smtp dial %s: %w", addr, err)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("smtp handshake: %w", err)
	}

	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsCfg := &tls.Config{ServerName: s.host}
		if err := client.StartTLS(tlsCfg); err != nil {
			client.Close()
			return nil, fmt.Errorf("smtp STARTTLS: %w", err)
		}
	}

	// Office 365 (and many modern SMTP servers) accept AUTH LOGIN, not AUTH PLAIN.
	// Go's stdlib only ships PlainAuth/CRAMMD5Auth, so we use a LOGIN implementation.
	auth := newLoginAuth(s.username, s.password)
	if err := client.Auth(auth); err != nil {
		client.Close()
		return nil, fmt.Errorf("smtp auth: %w", err)
	}

	return client, nil
}

// loginAuth implements the SMTP AUTH LOGIN mechanism (smtp.Auth interface).
// Required for Office 365, which rejects AUTH PLAIN with "504 5.7.4 Unrecognized authentication type".
type loginAuth struct {
	username string
	password string
}

func newLoginAuth(username, password string) smtp.Auth {
	return &loginAuth{username: username, password: password}
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS {
		return "", nil, errors.New("smtp LOGIN auth requires a TLS connection")
	}
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(fromServer))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unexpected SMTP server challenge: %q", fromServer)
	}
}
