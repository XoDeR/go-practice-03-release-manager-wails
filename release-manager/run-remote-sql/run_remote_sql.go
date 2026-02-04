package run_remote_sql

import (
	"context"
	"database/sql"
	"fmt"
	"net"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/ssh"
)

// ViaSSHDialer allows the SQL driver to use the SSH connection
type ViaSSHDialer struct {
	client *ssh.Client
}

func (d *ViaSSHDialer) Dial(ctx context.Context, addr string) (net.Conn, error) {
	return d.client.Dial("tcp", addr)
}

func RunRemoteSQL(sshHost, sshUser, sshPass, dbUser, dbPass, dbName, sqlQuery string) (string, error) {
	// 1. SSH Client Configuration
	sshConfig := &ssh.ClientConfig{
		User:            sshUser,
		Auth:            []ssh.AuthMethod{ssh.Password(sshPass)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Use a proper callback in production
	}

	// 2. Connect to SSH Server
	sshClient, err := ssh.Dial("tcp", sshHost+":22", sshConfig)
	if err != nil {
		return "", fmt.Errorf("SSH connection failed: %w", err)
	}
	defer sshClient.Close()

	// 3. Register the SSH dialer with the MySQL driver
	mysql.RegisterDialContext("mysql+ssh", (&ViaSSHDialer{client: sshClient}).Dial)

	// 4. Connect to the Database through the tunnel
	// Format: user:pass@mysql+ssh(remote_db_host:3306)/dbname
	dsn := fmt.Sprintf("%s:%s@mysql+ssh(127.0.0.1:3306)/%s", dbUser, dbPass, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return "", err
	}
	defer db.Close()

	// 5. Execute Command
	_, err = db.Exec(sqlQuery)
	if err != nil {
		return "", fmt.Errorf("SQL execution failed: %w", err)
	}

	return "SQL Command Executed Successfully", nil
}
