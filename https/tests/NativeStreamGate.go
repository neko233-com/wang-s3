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
	"path/filepath"
	"sort"
	"strconv"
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

// Streaming seed and chunk chain are independently reconstructed; no whole part buffer.
func streamSeed(req *http.Request, decoded int64) ([]byte, string) {
	scope := date[:8] + "/" + region + "/s3/aws4_request"
	prefix := "AWS4-HMAC-SHA256 Credential=" + access + "/" + scope + ",SignedHeaders="
	auth := req.Header.Get("Authorization")
	require(strings.HasPrefix(auth, prefix))
	parts := strings.Split(strings.TrimPrefix(auth, prefix), ",Signature=")
	require(len(parts) == 2)
	names := strings.Split(parts[0], ";")
	require(sort.StringsAreSorted(names))
	require(req.Header.Get("Content-Encoding") == "aws-chunked" && req.Header.Get("X-Amz-Decoded-Content-Length") == strconv.FormatInt(decoded, 10) && req.Header.Get("X-Amz-Content-Sha256") == "STREAMING-AWS4-HMAC-SHA256-PAYLOAD" && req.Header.Get("X-Amz-Date") == date && req.Header.Get("X-Amz-Security-Token") == token && len(req.TransferEncoding) == 0)
	required := map[string]bool{"host": false, "content-length": false, "content-encoding": false, "x-amz-decoded-content-length": false, "x-amz-content-sha256": false, "x-amz-date": false, "x-amz-security-token": false}
	var headers strings.Builder
	for _, name := range names {
		if found, ok := required[name]; ok {
			require(!found)
			required[name] = true
		}
		value := req.Header.Get(name)
		if name == "host" {
			value = req.Host
		}
		if name == "content-length" {
			value = strconv.FormatInt(req.ContentLength, 10)
		}
		headers.WriteString(name + ":" + strings.Join(strings.Fields(value), " ") + "\n")
	}
	for _, found := range required {
		require(found)
	}
	target := strings.SplitN(req.RequestURI, "?", 2)
	require(len(target) == 2)
	canonical := "PUT\n" + target[0] + "\n" + target[1] + "\n" + headers.String() + "\n" + parts[0] + "\nSTREAMING-AWS4-HMAC-SHA256-PAYLOAD"
	signText := "AWS4-HMAC-SHA256\n" + date + "\n" + scope + "\n" + digest([]byte(canonical))
	key := []byte("AWS4" + secret)
	for _, part := range []string{date[:8], region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	seed := hex.EncodeToString(mac(key, signText))
	require(hmac.Equal([]byte(seed), []byte(parts[1])))
	return key, seed
}
func verifyStream(req *http.Request, decoded int64, tail bool, mutate func()) bool {
	key, previous := streamSeed(req, decoded)
	reader := bufio.NewReaderSize(req.Body, 128<<10)
	buf := make([]byte, 65536)
	scope := date[:8] + "/" + region + "/s3/aws4_request"
	var logical, wire int64
	chunks := 0
	for {
		line, e := reader.ReadString('\n')
		if e != nil {
			if mutate != nil {
				return false
			}
			panic("missing signed terminal")
		}
		require(len(line) <= 128 && strings.HasSuffix(line, "\r\n"))
		parts := strings.Split(strings.TrimSuffix(line, "\r\n"), ";chunk-signature=")
		require(len(parts) == 2)
		n, e := strconv.ParseInt(parts[0], 16, 32)
		require(e == nil && n >= 0 && n <= 65536 && parts[0] == strconv.FormatInt(n, 16))
		expected := decoded - logical
		if expected > 65536 {
			expected = 65536
		}
		require(n == expected)
		_, e = io.ReadFull(reader, buf[:n])
		if e != nil && mutate != nil {
			return false
		}
		require(e == nil)
		ending := make([]byte, 2)
		_, e = io.ReadFull(reader, ending)
		if e != nil && mutate != nil {
			return false
		}
		require(e == nil && string(ending) == "\r\n")
		signText := "AWS4-HMAC-SHA256-PAYLOAD\n" + date + "\n" + scope + "\n" + previous + "\n" + digest(nil) + "\n" + digest(buf[:n])
		signature := hex.EncodeToString(mac(key, signText))
		require(hmac.Equal([]byte(signature), []byte(parts[1])))
		previous = signature
		wire += int64(len(line)) + n + 2
		if n == 0 {
			require(logical == decoded && wire == req.ContentLength)
			_, e = reader.ReadByte()
			require(e == io.EOF)
			return true
		}
		for i, b := range buf[:n] {
			expectedByte := byte(0)
			if tail {
				expectedByte = []byte{0, 255, 128, 127}[(logical+int64(i))%4]
			}
			require(b == expectedByte)
		}
		logical += n
		chunks++
		if chunks == 1 && mutate != nil {
			mutate()
		}
	}
}
func runCase(binary string, config *tls.Config, base string, mode string) {
	dir, e := os.MkdirTemp("", "s3-stream-fixture-")
	require(e == nil)
	defer os.RemoveAll(dir)
	for _, name := range []string{"ca.der", "wrong.der"} {
		data, e := os.ReadFile(filepath.Join(base, name))
		require(e == nil && len(data) < 16384)
		require(os.WriteFile(filepath.Join(dir, name), data, 0600) == nil)
	}
	path := filepath.Join(dir, "fixture.bin")
	f, e := os.Create(path)
	require(e == nil)
	total := int64(4)
	if mode == "complete" || mode == "mid_stream_changed" {
		total = 5242884
	}
	if mode == "source_mismatch" {
		require(f.Truncate(3) == nil)
	} else {
		require(f.Truncate(total) == nil)
		_, e = f.WriteAt([]byte{0, 255, 128, 127}, total-4)
		require(e == nil)
	}
	f.Close()
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	require(e == nil)
	defer listener.Close()
	tcp := listener.(*net.TCPListener)
	cmd := exec.Command(binary, mode, listener.Addr().String(), "fixture")
	if os.Getenv("CWANG") == "0" {
		cmd.Env = []string{"CWANG=0", "PATH="}
	}
	cmd.Dir = dir
	require(cmd.Start() == nil)
	ops := []string{"init", "part1", "complete"}
	if mode == "complete" {
		ops = []string{"init", "part1", "part2", "complete"}
	}
	if mode == "abort" || mode == "scope" || mode == "source_changed" {
		ops = []string{"init", "abort"}
	}
	if mode == "wrong_ca" {
		ops = []string{"init", "badtrust", "abort"}
	}
	if mode == "duplicate_etag" || mode == "mid_stream_changed" {
		ops = []string{"init", "part1"}
	}
	if mode == "source_mismatch" {
		ops = nil
	}
	const ns = "http://s3.amazonaws.com/doc/2006-03-01/"
	const init = `<InitiateMultipartUploadResult xmlns="` + ns + `"><Bucket>fixture</Bucket><Key>large</Key><UploadId>a+/=%2F&amp;x</UploadId></InitiateMultipartUploadResult>`
	const done = `<CompleteMultipartUploadResult xmlns="` + ns + `"><Bucket>fixture</Bucket><Key>large</Key><ETag>&quot;combined&quot;</ETag></CompleteMultipartUploadResult>`
	const upload = "a%2B%2F%3D%252F%26x"
	for _, op := range ops {
		tcp.SetDeadline(time.Now().Add(5 * time.Second))
		raw, e := tcp.Accept()
		require(e == nil)
		raw.SetDeadline(time.Now().Add(14 * time.Second))
		secure := tls.Server(raw, config)
		e = secure.Handshake()
		if op == "badtrust" {
			require(e != nil)
			raw.Close()
			continue
		}
		require(e == nil)
		state := secure.ConnectionState()
		require(state.Version == tls.VersionTLS13 && state.ServerName == "localhost" && state.NegotiatedProtocol == "http/1.1")
		req, e := http.ReadRequest(bufio.NewReader(secure))
		require(e == nil)
		status := "200 OK"
		data := ""
		extra := ""
		if strings.HasPrefix(op, "part") {
			number := op[len(op)-1:]
			require(req.Method == "PUT" && req.RequestURI == "/fixture/large?partNumber="+number+"&uploadId="+upload)
			decoded := int64(4)
			tail := true
			if (mode == "complete" || mode == "mid_stream_changed") && op == "part1" {
				decoded = 5242880
				tail = false
			}
			var mutate func()
			if mode == "mid_stream_changed" {
				mutate = func() { require(os.Truncate(path, 1) == nil) }
			}
			complete := verifyStream(req, decoded, tail, mutate)
			if mode == "mid_stream_changed" {
				require(!complete)
				secure.Close()
				continue
			}
			require(complete)
			extra = "ETag: \"part" + number + "\"\r\n"
			if mode == "duplicate_etag" {
				extra += "etag: \"part1\"\r\n"
			}
		} else {
			body, e := io.ReadAll(io.LimitReader(req.Body, 4096))
			require(e == nil && len(body) < 4096)
			signature(req, body)
			switch op {
			case "init":
				require(req.Method == "POST" && req.RequestURI == "/fixture/large?uploads=" && len(body) == 0)
				data = init
				if mode == "source_changed" {
					require(os.Truncate(path, 1) == nil)
				}
			case "abort":
				require(req.Method == "DELETE" && req.RequestURI == "/fixture/large?uploadId="+upload && len(body) == 0)
				status = "204 No Content"
			case "complete":
				require(req.Method == "POST" && req.RequestURI == "/fixture/large?uploadId="+upload)
				type Part struct {
					Number int    `xml:"PartNumber"`
					ETag   string `xml:"ETag"`
				}
				type Completion struct {
					XMLName xml.Name `xml:"CompleteMultipartUpload"`
					Parts   []Part   `xml:"Part"`
				}
				var parsed Completion
				require(xml.Unmarshal(body, &parsed) == nil && parsed.XMLName.Space == ns)
				count := 1
				if mode == "complete" {
					count = 2
				}
				require(len(parsed.Parts) == count)
				for i, part := range parsed.Parts {
					require(part.Number == i+1 && part.ETag == fmt.Sprintf("\"part%d\"", i+1))
				}
				data = done
			}
		}
		req.Body.Close()
		wire := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: application/xml\r\nContent-Length: %d\r\n%s\r\n%s", status, len(data), extra, data)
		_, e = secure.Write([]byte(wire))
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
	fmt.Println(mode, "PASS")
}
func main() {
	require(len(os.Args) == 2)
	base, e := os.Getwd()
	require(e == nil)
	cert, e := tls.LoadX509KeyPair("server.pem", "server.key")
	require(e == nil)
	config := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"complete", "small_success", "abort", "source_mismatch", "source_changed", "mid_stream_changed", "duplicate_etag", "wrong_ca", "scope"} {
		runCase(os.Args[1], config, base, mode)
	}
}
