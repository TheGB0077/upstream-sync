package mbox

import (
	"bufio"
	"bytes"
	"io"
	"net/mail"

	"github.com/emersion/go-mbox"
)

type Message struct {
	Header   mail.Header
	Preamble string // body before diff
	Diff     string // unified diff starting at first "diff --git" or "--- "
}

func ReadAll(r io.Reader) ([]*Message, error) {
	mboxReader := mbox.NewReader(r)

	var msgs []*Message
	for {
		mr, err := mboxReader.NextMessage()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		raw, err := io.ReadAll(mr)
		if err != nil {
			return nil, err
		}

		msg, err := parseMessage(raw)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

func parseMessage(raw []byte) (*Message, error) {
	br := bufio.NewReader(bytes.NewReader(raw))
	m, err := mail.ReadMessage(br)
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(m.Body)
	if err != nil {
		return nil, err
	}

	// Split body into preamble and diff at first diff marker.
	lines := bytes.Split(body, []byte("\n"))
	var pre, diff [][]byte
	found := false
	for _, line := range lines {
		if !found && (bytes.HasPrefix(line, []byte("diff --git ")) ||
			bytes.HasPrefix(line, []byte("--- ")) ||
			bytes.HasPrefix(line, []byte("Index: "))) {

			found = true
		}
		if found {
			diff = append(diff, line)
		} else {
			pre = append(pre, line)
		}
	}

	return &Message{
		Header:   m.Header,
		Preamble: string(bytes.Join(pre, []byte("\n"))),
		Diff:     string(bytes.Join(diff, []byte("\n"))),
	}, nil
}

func WriteAll(w io.Writer, msgs []*Message) error {
	bw := bufio.NewWriter(w)
	defer bw.Flush()

	for _, msg := range msgs {
		// Minimal "From " line
		if _, err := bw.WriteString("From nobody Thu Jan  1 00:00:00 1970\n"); err != nil {
			return err
		}

		// Headers.
		for k, vals := range msg.Header {
			for _, v := range vals {
				if _, err := bw.WriteString(k + ": " + v + "\n"); err != nil {
					return err
				}
			}
		}
		if _, err := bw.WriteString("\n"); err != nil {
			return err
		}

		// Body = preamble + diff.
		if msg.Preamble != "" {
			if _, err := bw.WriteString(msg.Preamble + "\n"); err != nil {
				return err
			}
		}
		if msg.Diff != "" {
			if _, err := bw.WriteString(msg.Diff + "\n"); err != nil {
				return err
			}
		}
	}
	return nil
}
