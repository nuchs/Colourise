package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	RESET         = "\033[0m"
	BOLD          = "\033[1m"
	DIM           = "\033[2m"
	ITALIC        = "\033[3m"
	UNDERLINE     = "\033[4m"
	BLACK         = "\033[30m"
	RED           = "\033[31m"
	GREEN         = "\033[32m"
	YELLOW        = "\033[33m"
	BLUE          = "\033[34m"
	MAGENTA       = "\033[35m"
	CYAN          = "\033[36m"
	LIGHT_GREY    = "\033[37"
	GREY          = "\033[90m"
	LIGHT_RED     = "\033[91m"
	LIGHT_GREEN   = "\033[92m"
	LIGHT_YELLOW  = "\033[93m"
	LIGHT_BLUE    = "\033[94m"
	LIGHT_MAGENTA = "\033[95m"
	LIGHT_CYAN    = "\033[96m"
	WHITE         = "\033[97m"
)

func main() {
	profile, err := parseArgs()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	colouriser, err := loadProfile(profile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		line := scan.Text()
		out := colouriser(line)
		fmt.Println(out)
	}
}

func parseArgs() (string, error) {
	profile := flag.String("profile", "", "specify which colour profile to use")
	flag.StringVar(profile, "p", *profile, "alias for -profile")
	flag.Parse()
	if *profile == "" {
		return "", errors.New("You must specify a profile")
	}
	return *profile, nil
}

func loadProfile(profile string) (func(string) string, error) {
	switch profile {
	case "gotest":
		return gotest, nil
	case "slog":
		return slogs, nil
	default:
		return nil, fmt.Errorf("Unrecongised profile: %s", profile)
	}
}

func gotest(line string) string {
	normal := strings.ToLower(strings.TrimSpace(line))

	switch {
	case strings.HasPrefix(normal, "ok"):
		return fmt.Sprintf("%s%s%s\n", GREEN, line, RESET)
	case strings.HasPrefix(normal, "ignore"):
		return fmt.Sprintf("%s%s%s\n", YELLOW, line, RESET)
	case strings.HasPrefix(normal, "fail"):
		return fmt.Sprintf("%s%s%s\n", RED, line, RESET)
	default:
		return line
	}
}

func levelColour(level string) string {
	switch level {
	case "DEBUG":
		return BOLD + GREEN
	case "INFO":
		return BOLD + GREY
	case "WARN":
		return BOLD + YELLOW
	case "ERROR":
		return BOLD + RED
	default:
		return WHITE
	}
}

var headRe = regexp.MustCompile(`(?P<datetime>\d\d\d\d/\d\d/\d\d \d\d:\d\d:\d\d)\s+(?P<level>DEBUG|INFO|WARN|ERROR)(?P<tail>.*)$`)
var kvRe = regexp.MustCompile(`(?P<key>[A-Za-z_][A-Za-z0-9_]*)(?<op>[:=])(?<value>[A-Za-z0-9_]+)`)

func slogs(line string) string {
	m := headRe.FindStringSubmatch(line)
	if m == nil {
		return line
	}

	datetime := m[headRe.SubexpIndex("datetime")]
	level := m[headRe.SubexpIndex("level")]
	tail := m[headRe.SubexpIndex("tail")]

	kvTmpl := fmt.Sprintf("%s$key%s%s$op%s%s$value%s", CYAN, RESET, RED, RESET, CYAN, RESET)
	fmt.Println("TAIL", tail)
	colTail := kvRe.ReplaceAllString(tail, kvTmpl)
	return fmt.Sprintf("%s%s%s %s%s%s %s", MAGENTA, datetime, RESET, levelColour(level), level, RESET, colTail)
}
