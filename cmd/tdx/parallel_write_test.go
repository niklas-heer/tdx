package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Processes writing different files share one history database. Contention on
// it, including a busy checkpoint on close, must not fail committed writes.
func TestCLI_ParallelWritesToDifferentFiles(t *testing.T) {
	const writers = 32
	for round := range 3 {
		dir := t.TempDir() // a fresh database exercises concurrent creation
		env := append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(dir, "config"))
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range writers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				file := filepath.Join(dir, fmt.Sprintf("todo-%d.md", i))
				for _, args := range [][]string{{file, "add", "task"}, {file, "toggle", "1"}} {
					command := exec.Command(testBinary, args...)
					command.Env = env
					if out, err := command.CombinedOutput(); err != nil {
						t.Errorf("round %d writer %d %s: %v\n%s", round, i, args[1], err, out)
						return
					}
				}
				if content, err := os.ReadFile(file); err != nil || !strings.Contains(string(content), "- [x] task") {
					t.Errorf("round %d writer %d: content %q (%v)", round, i, content, err)
				}
			}()
		}
		close(start)
		wg.Wait()
	}
}
