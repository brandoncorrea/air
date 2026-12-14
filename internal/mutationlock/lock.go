// Package mutationlock keeps the mutation runs on one machine to one at a time: their
// tests are timed, and two runs at once slow each other into false results.
package mutationlock

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// How often a waiting run tries the lock again.
const retryInterval = time.Second

// Take waits until no other run holds the lock at path, saying on out which run it
// waits for, and then how long it waited. It writes holder into the file, naming this
// run to those that wait for it. The lock lasts until every descriptor of the file it
// returns is closed, which the operating system does when the processes holding them end,
// however they end.
func Take(path, holder string, out io.Writer) (*os.File, error) {
	lock, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the mutation lock: %w", err)
	}
	if err := wait(lock, out); err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	if err := name(lock, holder); err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	return lock, nil
}

func wait(lock *os.File, out io.Writer) error {
	taken, err := tryLock(lock)
	if taken || err != nil {
		return err
	}

	start := time.Now()
	var announced string
	for !taken {
		if announced, err = announce(lock, announced, out); err != nil {
			return err
		}
		time.Sleep(retryInterval)
		if taken, err = tryLock(lock); err != nil {
			return err
		}
	}
	waited := time.Since(start).Round(time.Second)
	if _, err := fmt.Fprintf(out, "Waited %s for the mutation lock.\n", waited); err != nil {
		return fmt.Errorf("say how long this run waited: %w", err)
	}
	return nil
}

// tryLock takes lock, unless another run holds it.
func tryLock(lock *os.File) (bool, error) {
	err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("take the mutation lock: %w", err)
	}
	return true, nil
}

// announce says which run holds lock, unless it's the run last announced, and returns
// its name.
func announce(lock *os.File, announced string, out io.Writer) (string, error) {
	holder, err := os.ReadFile(lock.Name())
	if err != nil {
		return "", fmt.Errorf("read which run holds the mutation lock: %w", err)
	}
	if string(holder) == announced {
		return announced, nil
	}
	if _, err := fmt.Fprintf(out, "Waiting for the mutation lock, held by %s\n", holder); err != nil {
		return "", fmt.Errorf("say which run holds the mutation lock: %w", err)
	}
	return string(holder), nil
}

func name(lock *os.File, holder string) error {
	if err := lock.Truncate(0); err != nil {
		return fmt.Errorf("name this run in the mutation lock: %w", err)
	}
	if _, err := lock.WriteString(holder); err != nil {
		return fmt.Errorf("name this run in the mutation lock: %w", err)
	}
	return nil
}
