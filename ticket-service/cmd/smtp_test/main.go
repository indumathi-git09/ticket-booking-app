package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"
)

func main() {
	host := envOr("SMTP_HOST", "smtp.office365.com")
	port := envOr("SMTP_PORT", "587")
	username := envOr("SMTP_USERNAME", "indumathi@neelitech.com")
	password := envOr("SMTP_PASSWORD", "")
	from := envOr("SMTP_FROM", "indumathi@neelitech.com")
	to := envOr("SMTP_TEST_TO", from)

	if password == "" {
		fmt.Println("❌ SMTP_PASSWORD not set. Please set it as an environment variable.")
		fmt.Println("   Example: export SMTP_PASSWORD=your_password")
		os.Exit(1)
	}

	addr := net.JoinHostPort(host, port)
	fmt.Printf("🔍 Testing SMTP connection to %s ...\n", addr)

	// Step 1: TCP dial
	fmt.Println("1️⃣  Dialing TCP...")
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		fmt.Printf("   ❌ TCP dial failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("   ✅ TCP connection established")

	// Step 2: Create SMTP client
	fmt.Println("2️⃣  Creating SMTP client...")
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		fmt.Printf("   ❌ SMTP client failed: %v\n", err)
		os.Exit(1)
	}

	// Step 3: STARTTLS
	fmt.Println("3️⃣  Upgrading to TLS (STARTTLS)...")
	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsCfg := &tls.Config{ServerName: host}
		if err := client.StartTLS(tlsCfg); err != nil {
			client.Close()
			fmt.Printf("   ❌ STARTTLS failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("   ✅ TLS upgrade successful")
	}

	// Step 4: Authenticate with LOGIN auth (not PLAIN)
	fmt.Println("4️⃣  Authenticating with LOGIN auth...")
	auth := newLoginAuth(username, password)
	if err := client.Auth(auth); err != nil {
		client.Close()
		fmt.Printf("   ❌ LOGIN auth failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("   ✅ Authenticated as %s\n", username)

	// Step 5: Send test email
	fmt.Printf("5️⃣  Sending test email to %s ...\n", to)
	subject := "Subject: SMTP Connection Test - TicketBookingSystem\r\n"
	mime := "MIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n"
	body := "\r\nThis is a test email from TicketBookingSystem.\r\nSMTP connection is working!\r\n"

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\n%s%s%s", from, to, subject, mime, body)

	if err := client.Mail(from); err != nil {
		client.Close()
		fmt.Printf("   ❌ Set sender failed: %v\n", err)
		os.Exit(1)
	}
	if err := client.Rcpt(to); err != nil {
		client.Close()
		fmt.Printf("   ❌ Set recipient failed: %v\n", err)
		os.Exit(1)
	}

	w, err := client.Data()
	if err != nil {
		client.Close()
		fmt.Printf("   ❌ Open data failed: %v\n", err)
		os.Exit(1)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		w.Close()
		client.Close()
		fmt.Printf("   ❌ Write body failed: %v\n", err)
		os.Exit(1)
	}
	if err := w.Close(); err != nil {
		client.Close()
		fmt.Printf("   ❌ Close data failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("   ✅ Test email sent successfully!")

	client.Quit()
	fmt.Println("\n🎉 SMTP LOGIN auth test PASSED!")
}

// loginAuth implements the SMTP AUTH LOGIN mechanism (smtp.Auth interface).
// Required for Office 365, which rejects AUTH PLAIN.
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

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
