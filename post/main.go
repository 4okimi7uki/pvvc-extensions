// pvvc-post は自分で書いた文面を Slack に投稿するコマンド型（command）の拡張機能。
// データは取らない。レポートを送るときは pvvc report --notify を使う。
//
//	pvvc extension install 4okimi7uki/pvvc-extensions/post
//	pvvc post slack --text "Released v2.0.0"
//	echo "*Weekly summary*" | pvvc post slack
//
// Webhook URL は pvvc の slack.webhook_url。インストール時に許可すると、SLACK_WEBHOOK_URL で渡される。
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/term"
)

// maxTextLen は送れる本文の上限（Slack の text の上限は 40,000 文字）。
const maxTextLen = 40000

// 終了コードは pvvc にそろえる（1: 実行時のエラー、2: 指定ミス）。
const (
	exitRuntime = 1
	exitUsage   = 2
)

type usageError struct{ error }

const usage = `Post a message of your own to Slack.

Usage:
  pvvc post slack [--text <message>]

The message is read from stdin when --text is omitted.
To post the report itself, use pvvc report --notify instead.

Write the message in Slack mrkdwn, not Markdown:
  bold           *text*                  (not **text**)
  italic         _text_
  strikethrough  ~text~                  (not ~~text~~)
  link           <https://example.com|text>  (not [text](url))
  code           ` + "`code`" + `, or a block in triple backticks
  quote          > text
  list           - item  (plain text; there is no list syntax)
  heading        none; use a *bold* line
  table          none; align columns in a code block
  escape         & < > as &amp; &lt; &gt; (except in links)

Examples:
  pvvc post slack --text "Released v2.0.0"
  pvvc post slack --text "*Weekly summary*
- PV: 1,234,567 (+3.2%)
- Cost/PV: ¥0.0123"
  pvvc get --fields date,pv --format csv | pvvc post slack
`

func main() {
	if err := run(os.Args[1:], os.Stdin, term.IsTerminal(int(os.Stdin.Fd()))); err != nil {
		fmt.Fprintln(os.Stderr, "pvvc-post:", err)
		var u usageError
		if errors.As(err, &u) {
			os.Exit(exitUsage)
		}
		os.Exit(exitRuntime)
	}
}

func run(args []string, stdin io.Reader, stdinIsTerminal bool) error {
	fs := flag.NewFlagSet("post", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	text := fs.String("text", "", "message to send (read from stdin when omitted)")

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(os.Stderr, usage)
		if len(args) == 0 {
			return usageError{errors.New("specify where to post: slack")}
		}
		return nil
	}
	if args[0] != "slack" {
		return usageError{fmt.Errorf("unknown target %q (available: slack)", args[0])}
	}
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(os.Stderr, usage)
			return nil
		}
		return usageError{err}
	}
	if fs.NArg() > 0 {
		return usageError{fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))}
	}

	textSet := false
	fs.Visit(func(f *flag.Flag) { textSet = textSet || f.Name == "text" })
	msg, err := message(*text, textSet, stdin, stdinIsTerminal)
	if err != nil {
		return err
	}

	webhook := os.Getenv("SLACK_WEBHOOK_URL")
	if webhook == "" {
		return usageError{errors.New("SLACK_WEBHOOK_URL is not available\n" +
			"Set it with pvvc config set slack.webhook_url, and allow this extension to use it\n" +
			"(pvvc extension install --force 4okimi7uki/pvvc-extensions/post)")}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := send(ctx, http.DefaultClient, webhook, msg); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "✔ Sent to Slack")
	return nil
}

// message は本文を --text か stdin から読み、前後の空白を落とす。
func message(text string, textSet bool, stdin io.Reader, stdinIsTerminal bool) (string, error) {
	if !textSet {
		if stdinIsTerminal {
			return "", usageError{errors.New("pass the message with --text or on stdin")}
		}
		b, err := io.ReadAll(stdin)
		if err != nil {
			return "", fmt.Errorf("read the message from stdin: %w", err)
		}
		text = string(b)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return "", usageError{errors.New("the message is empty")}
	}
	if n := utf8.RuneCountInString(text); n > maxTextLen {
		return "", usageError{fmt.Errorf("the message is too long (%d characters, max %d)", n, maxTextLen)}
	}
	return text, nil
}

// send は text を Incoming Webhook に送る。5xx と通信エラーは 3 回まで送り直す。
func send(ctx context.Context, client *http.Client, webhook, text string) error {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return err
	}
	var lastErr error
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		lastErr = post(ctx, client, webhook, body)
		var status statusError
		if lastErr == nil || (errors.As(lastErr, &status) && status.code < 500) {
			return lastErr
		}
	}
	return lastErr
}

type statusError struct {
	code int
	body string
}

func (e statusError) Error() string {
	return fmt.Sprintf("slack: unexpected status %d: %s", e.code, e.body)
}

func post(ctx context.Context, client *http.Client, webhook string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		// URL に Webhook のシークレットが含まれるので、エラーには出さない。
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return fmt.Errorf("slack: request failed: %w", urlErr.Err)
		}
		return errors.New("slack: request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return statusError{code: resp.StatusCode, body: strings.TrimSpace(string(b))}
	}
	return nil
}
