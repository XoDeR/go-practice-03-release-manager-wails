package get_recent_commits

import (
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func GetRecentCommits(path string, count int) ([]string, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return nil, err
	}

	ref, _ := repo.Head()
	cIter, _ := repo.Log(&git.LogOptions{From: ref.Hash()})

	var messages []string
	err = cIter.ForEach(func(c *object.Commit) error {
		if len(messages) < count {
			messages = append(messages, c.Message)
			return nil
		}
		return fmt.Errorf("limit reached")
	})

	return messages, nil
}
