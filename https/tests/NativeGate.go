// Independent TLS1.3/SigV4 wire peer. All credentials and certificates synthetic.
package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

const access = "EXAMPLEACCESS"
const secret = "synthetic-local-secret"
const token = "synthetic-token"
const date = "20261229T000000Z"
const region = "us-east-1"

func require(ok bool) {
	if !ok {
		panic("synthetic peer contract failed")
	}
}
func digest(v []byte) string { h := sha256.Sum256(v); return hex.EncodeToString(h[:]) }
func mac(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(value))
	return h.Sum(nil)
}
func signature(req *http.Request, body []byte) {
	scope := date[:8] + "/" + region + "/s3/aws4_request"
	prefix := "AWS4-HMAC-SHA256 Credential=" + access + "/" + scope + ",SignedHeaders="
	auth := req.Header.Get("Authorization")
	require(strings.HasPrefix(auth, prefix))
	parts := strings.Split(strings.TrimPrefix(auth, prefix), ",Signature=")
	require(len(parts) == 2)
	names := strings.Split(parts[0], ";")
	require(sort.StringsAreSorted(names))
	required := map[string]bool{"host": false, "x-amz-content-sha256": false, "x-amz-date": false, "x-amz-security-token": false}
	require(req.Header.Get("X-Amz-Date") == date && req.Header.Get("X-Amz-Security-Token") == token && req.Header.Get("X-Amz-Content-Sha256") == digest(body))
	var headers strings.Builder
	for _, name := range names {
		if value, ok := required[name]; ok {
			require(!value)
			required[name] = true
		}
		value := req.Header.Get(name)
		if name == "host" {
			value = req.Host
		}
		headers.WriteString(name + ":" + strings.Join(strings.Fields(value), " ") + "\n")
	}
	for _, present := range required {
		require(present)
	}
	pieces := strings.SplitN(req.RequestURI, "?", 2)
	query := ""
	if len(pieces) == 2 {
		query = pieces[1]
	}
	canonical := req.Method + "\n" + pieces[0] + "\n" + query + "\n" + headers.String() + "\n" + parts[0] + "\n" + digest(body)
	toSign := "AWS4-HMAC-SHA256\n" + date + "\n" + scope + "\n" + digest([]byte(canonical))
	key := []byte("AWS4" + secret)
	for _, scopePart := range []string{date[:8], region, "s3", "aws4_request"} {
		key = mac(key, scopePart)
	}
	require(hmac.Equal([]byte(parts[1]), []byte(hex.EncodeToString(mac(key, toSign)))))
}
func main() {
	require(len(os.Args) == 2)
	binary := os.Args[1]
	cert, err := tls.LoadX509KeyPair("server.pem", "server.key")
	require(err == nil)
	config := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"put", "range", "wrong_ca", "wrong_name", "scope", "redirect", "wrong_etag", "duplicate", "truncate"} {
		listener, e := net.Listen("tcp", "127.0.0.1:0")
		require(e == nil)
		tcp := listener.(*net.TCPListener)
		endpoint := listener.Addr().String()
		_, port, e := net.SplitHostPort(endpoint)
		require(e == nil)
		host := "localhost:" + port
		if mode == "wrong_name" {
			host = "wrong.example:" + port
		}
		ca := "ca.der"
		if mode == "wrong_ca" {
			ca = "wrong.der"
		}
		cmd := exec.Command(binary, mode, endpoint, host, ca)
		require(cmd.Start() == nil)
		tcp.SetDeadline(time.Now().Add(2 * time.Second))
		connection, e := tcp.Accept()
		if mode == "scope" {
			require(e != nil)
			require(cmd.Wait() == nil)
			listener.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		require(e == nil)
		connection.SetDeadline(time.Now().Add(2 * time.Second))
		secure := tls.Server(connection, config)
		e = secure.Handshake()
		if mode == "wrong_ca" || mode == "wrong_name" {
			// No HTTP application data may arrive on trust/name failure.
			require(e != nil)
			connection.Close()
			require(cmd.Wait() == nil)
			listener.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		require(e == nil)
		state := secure.ConnectionState()
		require(state.Version == tls.VersionTLS13 && state.ServerName == "localhost" && state.NegotiatedProtocol == "http/1.1")
		req, e := http.ReadRequest(bufio.NewReader(secure))
		require(e == nil)
		body, e := io.ReadAll(io.LimitReader(req.Body, 5))
		require(e == nil && len(body) <= 4)
		req.Body.Close()
		signature(req, body)
		if mode == "put" || mode == "redirect" {
			require(req.Method == "PUT" && req.RequestURI == "/bucket/%E7%A9%BA%20%25//object?versionId=a%2Bb" && bytes.Equal(body, []byte{0, 255, 128, 127}))
			require(req.Header.Get("Content-Type") == "application/octet-stream")
			wire := "HTTP/1.1 200 OK\r\nETag: \"object-v1\"\r\nContent-Length: 0\r\n\r\n"
			if mode == "redirect" {
				wire = "HTTP/1.1 302 Found\r\nLocation: https://wrong.example:9/other\r\nContent-Length: 0\r\n\r\n"
			}
			_, e = secure.Write([]byte(wire))
			require(e == nil)
		} else {
			require(req.Method == "GET" && req.RequestURI == "/bucket/large" && len(body) == 0)
			require(req.Header.Get("Range") == "bytes=1099511627772-1099511627775" && req.Header.Get("If-Match") == "\"object-v1\"")
			tag := "\"object-v1\""
			if mode == "wrong_etag" {
				tag = "\"object-v2\""
			}
			wire := "HTTP/1.1 206 Partial Content\r\nContent-Range: bytes 1099511627772-1099511627775/1099511627776\r\nETag: " + tag + "\r\n"
			if mode == "duplicate" {
				wire += "etag: \"object-v1\"\r\n"
			}
			wire += "Content-Length: 4\r\n\r\n"
			_, e = secure.Write([]byte(wire))
			require(e == nil)
			if mode == "truncate" {
				_, e = secure.Write([]byte{0})
			} else {
				_, e = secure.Write([]byte{0, 255, 128, 127})
			}
			require(e == nil)
		}
		secure.Close()
		require(cmd.Wait() == nil)
		tcp.SetDeadline(time.Now().Add(150 * time.Millisecond))
		extra, e := tcp.Accept()
		if e == nil {
			extra.Close()
			panic("unexpected retry/redirect")
		}
		listener.Close()
		fmt.Println(mode, "PASS")
	}
}
