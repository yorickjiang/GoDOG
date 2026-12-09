package network

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type ftpConn struct {
	conn    net.Conn
	timeout time.Duration
	reader  *textproto.Reader
	writer  *textproto.Writer
}

func NewFTPConn(addr string, timeout time.Duration) (c *ftpConn, err error) {
	c = new(ftpConn)

	if c.conn, err = net.DialTimeout("tcp", addr, timeout); err != nil {
		return nil, err
	}

	c.timeout = timeout
	c.reader = textproto.NewReader(bufio.NewReader(c.conn))
	c.writer = textproto.NewWriter(bufio.NewWriter(c.conn))
	c.conn.SetReadDeadline(time.Now().Add(c.timeout))

	if _, _, err = c.reader.ReadResponse(FTPCodeServiceReady); err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to get welcome message. %w", err)
	}

	return c, nil
}

// close the connection.
func (c *ftpConn) Close() error {
	return c.conn.Close()
}

func (c *ftpConn) readReply(expectCode int) (int, string, error) {
	c.conn.SetReadDeadline(time.Now().Add(c.timeout))
	return c.reader.ReadResponse(expectCode)
}

func (c *ftpConn) SendCommand(expectCode int, format string, args ...any) (int, string, error) {
	c.conn.SetWriteDeadline(time.Now().Add(c.timeout))

	if err := c.writer.PrintfLine(format, args...); err != nil {
		return 0, "", err
	}

	c.conn.SetReadDeadline(time.Now().Add(c.timeout))
	code, msg, err := c.reader.ReadResponse(expectCode)

	if err != nil {
		return 0, "", err
	}

	return code, msg, err
}

func FTPDownload(f *Task, username, password string) error {
	offset := int64(0)
	flag := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	if f.Continue {
		if info, err := os.Stat(f.Path); err == nil {
			offset = info.Size()
			flag = os.O_WRONLY | os.O_CREATE | os.O_APPEND
		}
	}

	rawURL := f.URL
	pURL, err := url.Parse(rawURL)

	if err != nil {
		return fmt.Errorf("falied to parse URL. %w", err)
	}

	addr := pURL.Host
	path := pURL.Path

	if pURL.Port() == "" {
		addr += ":21"
	}

	conn, err := NewFTPConn(addr, time.Second*30)

	if err != nil {
		return fmt.Errorf("failed to connect to the server. %w", err)
	}

	defer conn.Close()

	if _, _, err = conn.SendCommand(FTPCodeNeedPassword, "USER %s", username); err != nil {
		return fmt.Errorf("failed to send USER command. %w", err)
	}

	if _, _, err = conn.SendCommand(FTPCodeLoggedIn, "PASS %s", password); err != nil {
		return fmt.Errorf("failed to send PASS command. %w", err)
	}

	if _, _, err = conn.SendCommand(FTPCodeCommandOk, "TYPE I"); err != nil {
		return fmt.Errorf("failed to send TYPE command. %w", err)
	}

	_, msg, err := conn.SendCommand(FTPCodePassiveMode, "PASV")

	if err != nil {
		return fmt.Errorf("failed to send PASV command. %w", err)
	}

	startIdx := strings.Index(msg, "(")
	endIdx := strings.LastIndex(msg, ")")

	if startIdx == -1 || endIdx == -1 || startIdx > endIdx {
		return errors.New("failed to get the address of data connection")
	}

	addrParts := strings.Split(msg[startIdx+1:endIdx], ",")

	if len(addrParts) != 6 {
		return errors.New("failed to get the address of data connection, invalid host")
	}

	host := strings.Join(addrParts[0:4], ".")
	port := 0

	for i, part := range addrParts[4:6] {
		iport, err := strconv.Atoi(part)

		if err != nil {
			return errors.New("failed to get the address of data connection, invalid port")
		}

		port |= iport << (byte(1-i) * 8)
	}

	if offset > 0 {
		// if REST is not supported, reset offset and flag to start over
		if _, _, err = conn.SendCommand(FTPCodeFileActionPending, "REST %d", offset); err != nil {
			offset = 0
			flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
		}
	}

	DataAddr := fmt.Sprintf("[%s]:%d", host, port)
	dconn, err := net.DialTimeout("tcp", DataAddr, conn.timeout)

	if err != nil {
		return errors.New("failed to active data connection")
	}

	defer dconn.Close()

	if _, _, err = conn.SendCommand(FTPCodeFileStatusOk, "RETR %s", path); err != nil {
		return fmt.Errorf("failed to send RETR command. %w", err)
	}

	fp, err := os.OpenFile(f.Path, flag, 0664)

	if err != nil {
		return fmt.Errorf("failed to open file. %w", err)
	}

	defer fp.Close()

	timer := time.AfterFunc(time.Minute, func() { dconn.Close() })
	defer timer.Stop()

	for {
		timer.Reset(30 * time.Second)
		_, err = io.CopyN(fp, dconn, 1024*30)

		if err == io.EOF {
			if _, _, err = conn.readReply(FTPCodeTransferComplete); err != nil {
				return fmt.Errorf("failed to complete the transfer. %w", err)
			}

			return nil
		} else if err != nil {
			return fmt.Errorf("failed to copy data. %w", err)
		}
	}
}
