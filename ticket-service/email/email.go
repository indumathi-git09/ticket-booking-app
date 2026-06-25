package email

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
)

type Sender struct {
	host     string
	port     string
	username string
	password string
	from     string
	to       string
}

func NewSender(host, port, username, password, from, to string) *Sender {
	return &Sender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		to:       to,
	}
}

func (s *Sender) SendBookingConfirmation(bookingID, source, destination, travelDate, ticketType string, seatsBooked int, totalPrice float64) error {
	to := s.to
	subject := fmt.Sprintf("Booking Confirmation - %s", bookingID)

	body := strings.Builder{}
	body.WriteString("Your ticket has been booked!\n\n")
	body.WriteString(fmt.Sprintf("Booking ID: %s\n", bookingID))
	body.WriteString(fmt.Sprintf("Route: %s → %s\n", source, destination))
	body.WriteString(fmt.Sprintf("Travel Date: %s\n", travelDate))
	body.WriteString(fmt.Sprintf("Ticket Type: %s\n", ticketType))
	body.WriteString(fmt.Sprintf("Seats: %d\n", seatsBooked))
	body.WriteString(fmt.Sprintf("Total Price: $%.2f\n", totalPrice))
	body.WriteString("\nThank you for booking with us!")

	fromAddr := mail.Address{Name: "", Address: s.from}
	toAddr := mail.Address{Name: "", Address: to}

	msg := strings.Builder{}
	msg.WriteString(fmt.Sprintf("From: %s\r\n", fromAddr.String()))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", toAddr.String()))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body.String())

	addr := fmt.Sprintf("%s:%s", s.host, s.port)

	// Dial with TLS for Office365 STARTTLS
	tlsConfig := &tls.Config{ServerName: s.host}

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("dial smtp: %w", err)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("create smtp client: %w", err)
	}
	defer client.Close()

	// Upgrade to TLS
	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("starttls: %w", err)
	}

	// Authenticate
	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}

	// Set sender and recipient
	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	// Send body
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("open data: %w", err)
	}
	if _, err := w.Write([]byte(msg.String())); err != nil {
		return fmt.Errorf("write body: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("close data: %w", err)
	}

	return client.Quit()
}
