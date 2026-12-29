// Independent synthetic ClickHouse HTTP peer on disposable TLS1.3 loopback.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func peer(raw *net.TCPConn, cfg *tls.Config, mode string) error {
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(3 * time.Second))
	socket := tls.Server(raw, cfg)
	if err := socket.Handshake(); err != nil {
		if mode == "wrong_ca" || mode == "wrong_name" {
			return nil
		}
		return err
	}
	if mode == "wrong_ca" || mode == "wrong_name" {
		return fmt.Errorf("unexpected verified handshake")
	}
	if socket.ConnectionState().NegotiatedProtocol != "http/1.1" {
		return fmt.Errorf("ALPN mismatch")
	}
	req, err := http.ReadRequest(bufio.NewReader(socket))
	if err != nil {
		return err
	}
	if req.Method != "POST" || req.URL.Path != "/" || req.Header.Get("Authorization") != "Basic "+base64.StdEncoding.EncodeToString([]byte("fixture:synthetic-fixture")) || req.Header.Get("Content-Type") != "text/plain; charset=utf-8" || req.ContentLength < 1 || req.ContentLength > 4096 {
		return fmt.Errorf("bad request envelope")
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, 4097))
	_ = req.Body.Close()
	if err != nil {
		return err
	}
	query := req.URL.Query()
	if query.Get("database") != "analytics" || query.Get("wait_end_of_query") != "1" || query.Get("max_result_bytes") != "4096" || query.Get("result_overflow_mode") != "throw" || query.Get("send_progress_in_http_headers") != "0" || query.Get("http_write_exception_in_output_format") != "0" {
		return fmt.Errorf("missing fixed query policy")
	}
	if mode == "insert" || mode == "insert_body" {
		if len(query) != 6 || string(body) != "INSERT INTO `game_events` (`player_id`, `event`) FORMAT TabSeparated\n7\t甲\\nmessage\n" {
			return fmt.Errorf("invalid typed insert")
		}
	} else {
		if len(query) != 7 || query.Get("param_name") != "玩家'&=?" || string(body) != "SELECT {name:String} FORMAT TabSeparated" {
			return fmt.Errorf("invalid typed SQL binding")
		}
	}
	write := func(text string) error { _, e := io.WriteString(socket, text); return e }
	reply := func(code, headers, body string) error {
		return write("HTTP/1.1 " + code + "\r\n" + headers + "Content-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n" + body)
	}
	switch mode {
	case "query":
		text := "玩家\t7\n"
		split := strings.Index(text, "玩") + 1
		if err = write("HTTP/1.1 200 OK\r\nContent-Type: text/tab-separated-values\r\nTransfer-Encoding: chunked\r\n\r\n"); err != nil {
			return err
		}
		for _, fragment := range []string{text[:split], text[split:]} {
			if err = write(fmt.Sprintf("%x\r\n", len(fragment)) + fragment + "\r\n"); err != nil {
				return err
			}
		}
		err = write("0\r\n\r\n")
	case "insert":
		err = reply("200 OK", "", "")
	case "insert_body":
		err = reply("200 OK", "", "unexpected")
	case "exception_header":
		err = reply("200 OK", "X-ClickHouse-Exception-Code: 395\r\n", "PRIVATE_SERVER_ERROR")
	case "exception_marker":
		err = reply("200 OK", "", "玩家\t7\n\r\n__exception__\r\nfixture\r\nPRIVATE_SERVER_ERROR\r\n")
	case "status":
		err = reply("500 Internal Server Error", "", "PRIVATE_SERVER_ERROR")
	case "redirect":
		err = reply("302 Found", "Location: https://wrong.example.test/\r\n", "")
	case "oversize":
		err = write("HTTP/1.1 200 OK\r\nContent-Length: 9999\r\n\r\n")
	case "stall":
		time.Sleep(350 * time.Millisecond)
	case "truncated":
		if err = write("HTTP/1.1 200 OK\r\nContent-Length: 10\r\n\r\nx"); err != nil {
			return err
		}
		return raw.Close()
	default:
		return fmt.Errorf("unexpected mode")
	}
	if err != nil {
		return err
	}
	_ = socket.Close()
	return nil
}
func run(bin, mode string, cfg *tls.Config) error {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer listener.Close()
	noDial := mode == "invalid_auth" || mode == "insecure" || mode == "bad_table"
	_ = listener.SetDeadline(time.Now().Add(4 * time.Second))
	if noDial {
		_ = listener.SetDeadline(time.Now().Add(300 * time.Millisecond))
	}
	done := make(chan error, 1)
	go func() {
		c, e := listener.AcceptTCP()
		if noDial {
			if e == nil {
				c.Close()
				done <- fmt.Errorf("invalid descriptor dialed network")
				return
			}
			if t, ok := e.(net.Error); ok && t.Timeout() {
				done <- nil
			} else {
				done <- e
			}
			return
		}
		if e != nil {
			done <- e
			return
		}
		if e = peer(c, cfg, mode); e != nil {
			done <- e
			return
		}
		_ = listener.SetDeadline(time.Now().Add(80 * time.Millisecond))
		c, e = listener.AcceptTCP()
		if e == nil {
			c.Close()
			done <- fmt.Errorf("unexpected replay")
			return
		}
		if t, ok := e.(net.Error); !ok || !t.Timeout() {
			done <- e
			return
		}
		done <- nil
	}()
	ca := "ca.der"
	if mode == "wrong_ca" {
		ca = "wrong.der"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, mode, listener.Addr().String(), ca)
	cmd.Env = []string{"CWANG=0", "PATH="}
	output, err := cmd.CombinedOutput()
	if err != nil {
		listener.Close()
		return fmt.Errorf("%s child: %w\n%s", mode, err, output)
	}
	if err = <-done; err != nil {
		return fmt.Errorf("%s peer: %w", mode, err)
	}
	fmt.Print(string(output))
	return nil
}
func main() {
	if len(os.Args) != 2 {
		panic("expected exact client")
	}
	cert, e := tls.LoadX509KeyPair("server.pem", "server.key")
	if e != nil {
		panic(e)
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"query", "insert", "insert_body", "exception_header", "exception_marker", "status", "redirect", "wrong_ca", "wrong_name", "invalid_auth", "insecure", "bad_table", "oversize", "stall", "truncated"} {
		if e = run(os.Args[1], mode, cfg); e != nil {
			panic(e)
		}
	}
	fmt.Println("ClickHouse HTTPS gate: 15 modes, synthetic only, no replay")
}
