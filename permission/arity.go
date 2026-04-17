package permission

import "strings"

// BashArity helps determine the "command arity" for bash-style commands
// This is used to extract the meaningful command prefix from shell input
var bashArity = map[string]int{
	"cat":     1, // cat file.txt
	"cd":      1, // cd /path/to/dir
	"chmod":   1, // chmod 755 script.sh
	"chown":   1, // chown user:group file.txt
	"cp":      1, // cp source.txt dest.txt
	"echo":    1, // echo "hello world"
	"env":     1, // env
	"export":  1, // export PATH=/usr/bin
	"grep":    1, // grep pattern file.txt
	"kill":    1, // kill 1234
	"killall": 1, // killall process
	"ln":      1, // ln -s source target
	"ls":      1, // ls -la
	"mkdir":   1, // mkdir new-dir
	"mv":      1, // mv old.txt new.txt
	"ps":      1, // ps aux
	"pwd":     1, // pwd
	"rm":      1, // rm file.txt
	"rmdir":   1, // rmdir empty-dir
	"sleep":   1, // sleep 5
	"source":  1, // source ~/.bashrc
	"tail":    1, // tail -f log.txt
	"touch":   1, // touch file.txt
	"unset":   1, // unset VAR
	"which":   1, // which node
	"aws":     3, // aws s3 ls
	"az":      3, // az storage blob list
	"bazel":   2, // bazel build
	"brew":    2, // brew install node
	"bun":     2, // bun install
	"bun run": 3, // bun run dev
	"bun x":   3, // bun x vite
	"cargo":   2, // cargo build
	// ... add more as needed (truncated for space)
	"docker":         2, // docker run nginx
	"docker compose": 3, // docker compose up
	"git":            2, // git checkout main
	"git config":     3, // git config user.name
	"go":             2, // go build
	"kubectl":        2, // kubectl get pods
	"npm":            2, // npm install
	"npm run":        3, // npm run dev
	"pnpm":           2, // pnpm install
	"pnpm run":       3, // pnpm run dev
	"python":         2, // python -m venv env
	"yarn":           2, // yarn add react
	"yarn run":       3, // yarn run dev
}

// Prefix returns the meaningful command prefix from tokenized input
// It uses the arity map to determine how many tokens constitute the "command"
func Prefix(tokens []string) []string {
	// Try matching from longest to shortest prefix
	for length := len(tokens); length > 0; length-- {
		prefix := strings.Join(tokens[:length], " ")
		if arity, exists := bashArity[prefix]; exists {
			if arity <= len(tokens) {
				return tokens[:arity]
			}
		}
	}

	// Default: return first token if exists
	if len(tokens) == 0 {
		return []string{}
	}
	return tokens[:1]
}
