package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/go-git/go-git/v5/config"

	"github.com/go-git/go-git/v5"
	"gopkg.in/ini.v1"
)

type GitRemote struct {
	URLs []string
}

var GitConfigName = ".gitconfig"

// 版本信息，编译时通过 -ldflags "-X main.version=v1.0.0" 注入
var version = "dev"

func parseConfigRemote() *GitRemote {
	gr := &GitRemote{}
	cfg, err := ini.LoadSources(ini.LoadOptions{AllowShadows: true}, GitConfigName)
	if err != nil {
		fmt.Println(".gitconfig not found")
		return nil
	}
	s, err := cfg.GetSection("remote \"origin\"")
	if err != nil {
		fmt.Println("remote \"origin\" not found")
		return nil
	}
	gr.URLs = append(gr.URLs, s.Key("url").ValueWithShadows()...)
	gr.URLs = append(gr.URLs, s.Key("pushurl").ValueWithShadows()...)
	gr.URLs = removeDuplicate(gr.URLs)
	return gr
}

func readRepoRemote(repo *git.Repository) *GitRemote {
	gr := &GitRemote{}
	remotes, err := repo.Remotes()
	if err != nil || len(remotes) == 0 {
		return nil
	}
	gr.URLs = remotes[0].Config().URLs
	gr.URLs = removeDuplicate(gr.URLs)
	return gr
}

func save(gr *GitRemote) {
	cfg := strings.Builder{}
	cfg.WriteString("[remote \"origin\"]\n")

	// 设置 url
	for _, url := range gr.URLs {
		_, _ = fmt.Fprintf(&cfg, "url = %s\n", url)
	}

	_ = os.WriteFile(GitConfigName, []byte(cfg.String()), 0666)
}

func switchCmd(gr *GitRemote) {
	if len(gr.URLs) <= 1 {
		return
	}
	// 把第一个 url 移到末尾
	gr.URLs = append(gr.URLs[1:], gr.URLs[0])
	save(gr)
}

func apply(repo *git.Repository, gr *GitRemote) {
	fmt.Println(gr.URLs)
	_ = repo.DeleteRemote("origin")
	_, _ = repo.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: gr.URLs,
	})
	remotes, _ := repo.Remotes()
	if len(remotes) > 0 {
		grv := exec.Command("git", "remote", "-v")
		output, _ := grv.CombinedOutput()
		fmt.Println(string(output))
	}
}

func removeDuplicate[T comparable](sliceList []T) []T {
	allKeys := make(map[T]bool)
	var list []T
	for _, item := range sliceList {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}

const usage = `Usage: git sync [command]

  git sync                     Apply .gitconfig to origin
  git sync save                Save remote URLs to .gitconfig
  git sync switch              Move the first URL to the end and apply
  git sync version             Print the build version (-v, --version)
  git sync help                Show this help (-h)`

func main() {
	args := os.Args[1:]
	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	var command string
	if len(args) == 1 {
		command = args[0]
		switch command {
		case "version", "-v", "--version":
			fmt.Println(version)
			return
		case "help", "-h", "--help":
			fmt.Println(usage)
			return
		case "save", "switch":
			// Both commands require a repository.
		default:
			fmt.Fprintf(os.Stderr, "Unknown command %q\n%s\n", command, usage)
			os.Exit(2)
		}
	}

	repo, err := git.PlainOpen(".")
	if err != nil {
		fmt.Println("git repo not found")
		return
	}

	if command == "" {
		if cr := parseConfigRemote(); cr != nil {
			apply(repo, cr)
		}
		return
	}

	rr := readRepoRemote(repo)
	if rr == nil {
		return
	}
	if command == "save" {
		save(rr)
		return
	}
	switchCmd(rr)
	apply(repo, rr)
}
