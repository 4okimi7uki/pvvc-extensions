// pvvc-echo は通知型（notify）の拡張機能のサンプル。
// 受け取ったデータの概要を標準出力に書く（pvvc の完了表示としてそのまま流れる）。
//
//	pvvc extension install 4okimi7uki/pvvc-extensions/echo
//	pvvc report --notify=echo
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/4okimi7uki/pvvc/pkg/pvvcsdk"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "pvvc-echo:", err)
		os.Exit(1)
	}
}

func run() error {
	in, err := pvvcsdk.ReadSinkInput(os.Stdin)
	if err != nil {
		return err
	}

	ds := in.Data
	fmt.Printf("\n echo: %s → %s, %d days, fields %v\n", ds.From, ds.To, len(ds.Days), ds.Fields)
	for _, d := range ds.Days {
		var (
			date string
			pv   json.Number
			cost json.Number
		)
		if err := d.Decode("date", &date); err != nil {
			return err
		}
		if err := d.Decode("pv", &pv); err != nil {
			return err
		}
		if err := d.Decode("cost_usd", &cost); err != nil {
			return err
		}
		fmt.Printf("   %s  pv=%s  cost_usd=%s\n", date, pv, cost)
	}
	if in.Analysis != nil {
		fmt.Printf("   analysis by %s (%s): %d chars\n", in.Analysis.LLM, in.Analysis.Model, len([]rune(in.Analysis.Body)))
	}
	return nil
}
