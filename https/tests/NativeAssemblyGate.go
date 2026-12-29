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
	"path/filepath"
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
func runCase(binary string, config *tls.Config, base string, mode string) {
	dir, e := os.MkdirTemp("/fixture", "s3-assembly-fixture-")
	require(e == nil)
	defer os.RemoveAll(dir)
	require(os.Mkdir(filepath.Join(dir, "assets"), 0700) == nil)
	for _, name := range []string{"ca.der", "wrong.der"} {
		data, e := os.ReadFile(filepath.Join(base, name))
		require(e == nil && len(data) < 16384)
		require(os.WriteFile(filepath.Join(dir, name), data, 0600) == nil)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	require(e == nil)
	defer listener.Close()
	tcp := listener.(*net.TCPListener)
	ca := "ca.der"
	if mode == "wrong_ca" {
		ca = "wrong.der"
	}
	host := "localhost:" + fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	counted := func(v string) string { return fmt.Sprintf("%d:%s", len([]byte(v)), v) }
	identity := digest([]byte("wang-s3-download/1\n" + counted(host) + counted("/asset/空") + counted("\"v1\"") + counted("7") + counted("4")))
	chain := digest([]byte("wang-s3-download-chain/1\n" + identity))
	chain = digest([]byte(fmt.Sprintf("wang-s3-download-chain/1\n%s\n0\n4\n%s\n", chain, digest([]byte{0, 255, 128, 127}))))
	chain = digest([]byte(fmt.Sprintf("wang-s3-download-chain/1\n%s\n4\n3\n%s\n", chain, digest([]byte{170, 187, 204}))))
	cmd := exec.Command(binary, mode, listener.Addr().String(), ca, chain)
	if os.Getenv("CWANG") == "0" {
		cmd.Env = []string{"CWANG=0", "PATH="}
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = dir
	require(cmd.Start() == nil)
	count := 1
	if mode == "complete" || mode == "race" || mode == "wrong_chain" || mode == "wrong_second_etag" {
		count = 2
	}
	if mode == "scope" || mode == "occupied" {
		count = 0
	}
	for index := 0; index < count; index++ {
		tcp.SetDeadline(time.Now().Add(4 * time.Second))
		raw, e := tcp.Accept()
		require(e == nil)
		raw.SetDeadline(time.Now().Add(4 * time.Second))
		secure := tls.Server(raw, config)
		e = secure.Handshake()
		if mode == "wrong_ca" {
			require(e != nil)
			raw.Close()
			continue
		}
		require(e == nil)
		state := secure.ConnectionState()
		require(state.Version == tls.VersionTLS13 && state.ServerName == "localhost" && state.NegotiatedProtocol == "http/1.1")
		req, e := http.ReadRequest(bufio.NewReader(secure))
		require(e == nil)
		body, e := io.ReadAll(io.LimitReader(req.Body, 1))
		require(e == nil && len(body) == 0)
		req.Body.Close()
		signature(req, body)
		require(req.Method == "GET" && req.RequestURI == "/asset/%E7%A9%BA" && req.Header.Get("If-Match") == "\"v1\"")
		start, end, total := "0", "3", "7"
		data := []byte{0, 255, 128, 127}
		if index == 1 {
			start, end = "4", "6"
			data = []byte{170, 187, 204}
		}
		require(req.Header.Get("Range") == "bytes="+start+"-"+end)
		if mode == "wrong_total" {
			total = "8"
		}
		tag := "\"v1\""
		if mode == "wrong_etag" || mode == "wrong_second_etag" && index == 1 {
			tag = "\"changed\""
		}
		wire := fmt.Sprintf("HTTP/1.1 206 Partial Content\r\nContent-Range: bytes %s-%s/%s\r\nETag: %s\r\nContent-Length: %d\r\n\r\n", start, end, total, tag, len(data))
		_, e = secure.Write(append([]byte(wire), data...))
		require(e == nil)
		secure.Close()
	}
	require(cmd.Wait() == nil)
	tcp.SetDeadline(time.Now().Add(200 * time.Millisecond))
	extra, e := tcp.Accept()
	if e == nil {
		extra.Close()
		panic("unexpected retry")
	}
	entries, e := os.ReadDir(filepath.Join(dir, "assets"))
	require(e == nil)
	expected := 0
	if mode == "complete" || mode == "occupied" || mode == "race" {
		expected = 1
	}
	require(len(entries) == expected)
	if expected == 1 {
		require(entries[0].Name() == "out")
		data, e := os.ReadFile(filepath.Join(dir, "assets", "out"))
		require(e == nil)
		if mode == "complete" {
			require(bytes.Equal(data, []byte{0, 255, 128, 127, 170, 187, 204}))
		} else {
			require(bytes.Equal(data, []byte("old")))
		}
	}
	fmt.Println(mode, "PASS")
}
func main() {
	require(len(os.Args) == 2)
	base, e := os.Getwd()
	require(e == nil)
	cert, e := tls.LoadX509KeyPair("server.pem", "server.key")
	require(e == nil)
	config := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"complete", "wrong_etag", "wrong_total", "wrong_second_etag", "occupied", "race", "wrong_chain", "early", "wrong_ca", "scope"} {
		runCase(os.Args[1], config, base, mode)
	}
}
