package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/killedjun/focus-timer/internal/ipc"
	"github.com/killedjun/focus-timer/internal/store"
)

func exportCSV(w io.Writer, s store.Saves) error {
	csvWriter := csv.NewWriter(w)
	if err := csvWriter.Write([]string{"session_id", "completed_at", "minutes", "total"}); err != nil {
		return err
	}
	for _, session := range s.Sessions {
		if err := csvWriter.Write([]string{session.ID, session.CompletedAt.Format(time.RFC3339), strconv.Itoa(session.Minutes), strconv.Itoa(s.Total)}); err != nil {
			return err
		}
	}
	if len(s.Sessions) == 0 && s.Total > 0 {
		if err := csvWriter.Write([]string{"", "", "0", strconv.Itoa(s.Total)}); err != nil {
			return err
		}
	}
	csvWriter.Flush()
	return csvWriter.Error()
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("focusctl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	help := fs.Bool("help", false, "show help and exit")
	status := fs.Bool("status", false, "query local FocusAgent and exit")
	output := fs.String("export", "", "CSV output path; '-' means stdout")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "FocusTimer v0.3.0 - CSV export and agent status")
		fmt.Fprintln(stdout, "Usage: focusctl --help | --export <file.csv|-> | --status")
		fmt.Fprintln(stdout, "Reads %APPDATA%/FocusTimer/saves.json; never modifies saves.")
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *help || len(args) == 0 {
		fs.Usage()
		return 0
	}
	if *status && *output == "" && fs.NArg() == 0 {
		path, err := ipc.PortPath()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		response, err := ipc.Call(path, "status")
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(response); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if *status || *output == "" || fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	path, err := store.Path()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	s, err := store.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *output == "-" {
		err = exportCSV(stdout, s)
	} else {
		var file *os.File
		file, err = os.Create(*output)
		if err == nil {
			err = exportCSV(file, s)
			closeErr := file.Close()
			if err == nil {
				err = closeErr
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
