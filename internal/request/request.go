package request

import (
	"errors"
	"io"
	"strings"
)

const bufferSize int = 8

type RequestState int

const (
	Initialized RequestState = iota
	Done
)

type Request struct {
	RequestLine RequestLine
	State       RequestState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func formatRequestLine(data []byte) (*RequestLine, int, error) {
	request := string(data)
	requestSlice, _, found := strings.Cut(request, "\r\n")
	if !found {
		return nil, 0, nil
	}
	requestParts := strings.Split(requestSlice, " ")

	if len(requestParts) != 3 {
		return nil, 0, errors.New("malformated request line")
	}

	httpVersion, reqTarget, method := strings.Split(requestParts[2], "/")[1], requestParts[1], requestParts[0]

	if httpVersion != "1.1" {
		return nil, 0, errors.New("wrong http version")
	}

	if reqTarget[0] != '/' {
		return nil, 0, errors.New("malformed request target")
	}

	if method != strings.ToUpper(method) {
		return nil, 0, errors.New("malformed method")
	}
	return &RequestLine{httpVersion, reqTarget, method}, len([]byte(requestSlice)) + 2, nil
}

func (r *Request) parse(data []byte) (int, error) {
	var bytesRead int
	if r.State == Done {
		return 0, errors.New("should not parse done request")
	}
	if r.State == Initialized {
		line, bytesRead, err := formatRequestLine(data)
		if err != nil {
			return 0, err
		}

		if bytesRead == 0 {
			return 0, nil
		}

		r.RequestLine = *line
		r.State = Done
	}

	return bytesRead, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)
	readToIndex := 0
	r := Request{State: Initialized}

	for r.State != Done {
		if len(buf) == readToIndex {
			newBuf := make([]byte, 2*cap(buf))
			copy(newBuf, buf)
			buf = newBuf
		}

		numBytes, err := reader.Read(buf[readToIndex:])
		if errors.Is(err, io.EOF) {
			r.State = Done
			break
		}
		readToIndex += numBytes

		parsedBytes, err := r.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[parsedBytes:readToIndex])
		readToIndex -= parsedBytes
	}

	return &r, nil
}
