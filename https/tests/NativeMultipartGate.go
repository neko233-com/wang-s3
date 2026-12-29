// Independent TLS1.3/SigV4 wire peer. All credentials and certificates synthetic.
package main

import (
	"bufio"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/xml"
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
	cert, e := tls.LoadX509KeyPair("server.pem", "server.key")
	require(e == nil)
	config := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	const path = "/fixture/%E7%A9%BA%26x"
	const query = "a%2B%2F%3D%252F%26x"
	const ns = "http://s3.amazonaws.com/doc/2006-03-01/"
	const init = `<InitiateMultipartUploadResult xmlns="` + ns + `"><Bucket>fixture</Bucket><Key>空&amp;x</Key><UploadId>a+/=%2F&amp;x</UploadId></InitiateMultipartUploadResult>`
	const done = `<CompleteMultipartUploadResult xmlns="` + ns + `"><Location>https://wrong.example:9/never</Location><Bucket>fixture</Bucket><Key>空&amp;x</Key><ETag>&quot;combined-1&quot;</ETag></CompleteMultipartUploadResult>`
	for _, mode := range []string{"complete", "abort", "invalid_plan", "init_error", "part_duplicate", "complete_error", "complete_redirect", "complete_truncate", "wrong_ca", "wrong_name", "scope"} {
		listener, e := net.Listen("tcp", "127.0.0.1:0")
		require(e == nil)
		tcp := listener.(*net.TCPListener)
		endpoint := listener.Addr().String()
		_, port, e := net.SplitHostPort(endpoint)
		require(e == nil)
		host := "localhost:" + port
		ca := "ca.der"
		if mode == "wrong_name" {
			host = "wrong.example:" + port
		}
		if mode == "wrong_ca" {
			ca = "wrong.der"
		}
		cmd := exec.Command(binary, mode, endpoint, host, ca)
		if os.Getenv("CWANG") == "0" {
			cmd.Env = []string{"CWANG=0", "PATH="}
		}
		require(cmd.Start() == nil)
		ops := []string{"init", "part", "complete"}
		if mode == "abort" {
			ops = []string{"init", "abort"}
		}
		if mode == "init_error" || mode == "wrong_ca" || mode == "wrong_name" {
			ops = []string{"init"}
		}
		if mode == "part_duplicate" {
			ops = []string{"init", "part"}
		}
		if mode == "invalid_plan" || mode == "scope" {
			ops = nil
		}
		for _, op := range ops {
			tcp.SetDeadline(time.Now().Add(3 * time.Second))
			conn, e := tcp.Accept()
			require(e == nil)
			conn.SetDeadline(time.Now().Add(3 * time.Second))
			secure := tls.Server(conn, config)
			e = secure.Handshake()
			if mode == "wrong_ca" || mode == "wrong_name" {
				require(e != nil)
				conn.Close()
				continue
			}
			require(e == nil)
			state := secure.ConnectionState()
			require(state.Version == tls.VersionTLS13 && state.ServerName == "localhost" && state.NegotiatedProtocol == "http/1.1")
			req, e := http.ReadRequest(bufio.NewReader(secure))
			require(e == nil)
			body, e := io.ReadAll(io.LimitReader(req.Body, 1025))
			require(e == nil && len(body) <= 1024)
			req.Body.Close()
			signature(req, body)
			status := "200 OK"
			data := ""
			extra := ""
			switch op {
			case "init":
				require(req.Method == "POST" && req.RequestURI == path+"?uploads=" && len(body) == 0)
				data = init
				if mode == "init_error" {
					data = `<Error><Code>InternalError</Code></Error>`
				}
			case "part":
				require(req.Method == "PUT" && req.RequestURI == path+"?partNumber=1&uploadId="+query && hex.EncodeToString(body) == "00ff807f")
				extra = "ETag: \"part1\"\r\n"
				if mode == "part_duplicate" {
					extra += "etag: \"part1\"\r\n"
				}
			case "abort":
				require(req.Method == "DELETE" && req.RequestURI == path+"?uploadId="+query && len(body) == 0)
				status = "204 No Content"
			case "complete":
				require(req.Method == "POST" && req.RequestURI == path+"?uploadId="+query)
				type Part struct {
					Number int    `xml:"PartNumber"`
					ETag   string `xml:"ETag"`
				}
				type Completion struct {
					XMLName xml.Name `xml:"CompleteMultipartUpload"`
					Parts   []Part   `xml:"Part"`
				}
				var parsed Completion
				require(xml.Unmarshal(body, &parsed) == nil && parsed.XMLName.Space == ns && len(parsed.Parts) == 1 && parsed.Parts[0].Number == 1 && parsed.Parts[0].ETag == "\"part1\"")
				data = done
				if mode == "complete_error" {
					data = `<Error><Code>InternalError</Code></Error>`
				}
				if mode == "complete_redirect" {
					status = "302 Found"
					extra = "Location: https://wrong.example:9/never\r\n"
					data = ""
				}
			}
			size := len(data)
			if mode == "complete_truncate" && op == "complete" {
				data = data[:10]
			}
			wire := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: application/xml\r\nContent-Length: %d\r\n%s\r\n%s", status, size, extra, data)
			_, e = secure.Write([]byte(wire))
			require(e == nil)
			secure.Close()
		}
		require(cmd.Wait() == nil)
		tcp.SetDeadline(time.Now().Add(200 * time.Millisecond))
		extra, e := tcp.Accept()
		if e == nil {
			extra.Close()
			panic("unexpected retry/dispatch")
		}
		listener.Close()
		fmt.Println(mode, "PASS")
	}
}
