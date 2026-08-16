package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法:")
		fmt.Println("  tagrel next <major|minor|patch>   # 基于最新 tag bump 并打新 tag")
		fmt.Println("  tagrel list                        # 列出已有 tag")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "next":
		if len(os.Args) < 3 {
			fmt.Println("next 需要 major/minor/patch")
			os.Exit(2)
		}
		if err := doNext(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "list":
		out, err := gitOutput("tag", "--list", "--sort=v:refname")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(out)
	default:
		fmt.Printf("未知命令 %q\n", os.Args[1])
		os.Exit(2)
	}
}

// latestTag 取最新一个语义化 tag，没有则返回 "0.0.0"。
func latestTag() string {
	out, err := gitOutput("tag", "--list", "--sort=v:refname")
	if err != nil {
		return "0.0.0"
	}
	lines := strings.FieldsFunc(out, func(r rune) bool { return r == '\n' })
	if len(lines) == 0 {
		return "0.0.0"
	}
	return strings.TrimSpace(lines[len(lines)-1])
}

func doNext(kind string) error {
	cur := latestTag()
	next := bump(cur, kind)
	if next == "" {
		return fmt.Errorf("bump 类型必须是 major/minor/patch，收到 %q", kind)
	}
	// 打轻量 tag
	if err := runGit("tag", next); err != nil {
		return fmt.Errorf("打 tag %s 失败: %w", next, err)
	}
	fmt.Printf("%s -> %s (已打 tag，未推送)\n", cur, next)
	fmt.Println("推送: git push origin " + next)
	return nil
}

func bump(v, kind string) string {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return ""
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	pat, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return ""
	}
	switch kind {
	case "major":
		maj++
		min, pat = 0, 0
	case "minor":
		min++
		pat = 0
	case "patch":
		pat++
	default:
		return ""
	}
	return fmt.Sprintf("v%d.%d.%d", maj, min, pat)
}

func gitOutput(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	return string(out), err
}

func runGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
