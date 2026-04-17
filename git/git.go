package git

import (
	"fmt"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Manager handles git operations
type Manager struct {
	repo *git.Repository
	path string
}

// NewManager creates a new git manager
func NewManager(repoPath string) (*Manager, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open repository: %w", err)
	}

	return &Manager{
		repo: repo,
		path: repoPath,
	}, nil
}

// Clone clones a repository
func Clone(url, path string) (*Manager, error) {
	repo, err := git.PlainClone(path, false, &git.CloneOptions{
		URL:      url,
		Progress: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to clone repository: %w", err)
	}

	return &Manager{
		repo: repo,
		path: path,
	}, nil
}

// Status gets the repository status
func (m *Manager) Status() (*git.Status, error) {
	worktree, err := m.repo.Worktree()
	if err != nil {
		return nil, err
	}

	return worktree.Status()
}

// Add stages files
func (m *Manager) Add(files []string) error {
	worktree, err := m.repo.Worktree()
	if err != nil {
		return err
	}

	for _, file := range files {
		if _, err := worktree.Add(file); err != nil {
			return fmt.Errorf("failed to add %s: %w", file, err)
		}
	}

	return nil
}

// Commit creates a commit
func (m *Manager) Commit(message, authorName, authorEmail string) (string, error) {
	worktree, err := m.repo.Worktree()
	if err != nil {
		return "", err
	}

	hash, err := worktree.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  authorName,
			Email: authorEmail,
			When:  time.Now(),
		},
	})
	if err != nil {
		return "", err
	}

	return hash.String(), nil
}

// Push pushes commits to remote
func (m *Manager) Push(remote, branch string) error {
	return m.repo.Push(&git.PushOptions{
		RemoteName: remote,
		RefSpecs: []git.RefSpec{
			git.RefSpec(fmt.Sprintf("refs/heads/%s:refs/heads/%s", branch, branch)),
		},
	})
}

// Pull pulls changes from remote
func (m *Manager) Pull(remote, branch string) error {
	worktree, err := m.repo.Worktree()
	if err != nil {
		return err
	}

	return worktree.Pull(&git.PullOptions{
		RemoteName:    remote,
		ReferenceName: plumbing.NewBranchReferenceName(branch),
	})
}

// CreateBranch creates a new branch
func (m *Manager) CreateBranch(name string) error {
	headRef, err := m.repo.Head()
	if err != nil {
		return err
	}

	ref := plumbing.NewHashReference(plumbing.NewBranchReferenceName(name), headRef.Hash())
	return m.repo.Storer.SetReference(ref)
}

// Checkout switches to a branch
func (m *Manager) Checkout(branch string) error {
	worktree, err := m.repo.Worktree()
	if err != nil {
		return err
	}

	return worktree.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName(branch),
	})
}

// Log gets commit history
func (m *Manager) Log(limit int) ([]*object.Commit, error) {
	iter, err := m.repo.Log(&git.LogOptions{})
	if err != nil {
		return nil, err
	}

	var commits []*object.Commit
	count := 0
	err = iter.ForEach(func(c *object.Commit) error {
		if limit > 0 && count >= limit {
			return fmt.Errorf("limit reached")
		}
		commits = append(commits, c)
		count++
		return nil
	})

	if err != nil && err.Error() != "limit reached" {
		return nil, err
	}

	return commits, nil
}

// Diff gets the diff between two commits
func (m *Manager) Diff(from, to string) (string, error) {
	// Get commits
	fromCommit, err := m.repo.CommitObject(plumbing.NewHash(from))
	if err != nil {
		return "", err
	}

	toCommit, err := m.repo.CommitObject(plumbing.NewHash(to))
	if err != nil {
		return "", err
	}

	// Get trees
	fromTree, err := fromCommit.Tree()
	if err != nil {
		return "", err
	}

	toTree, err := toCommit.Tree()
	if err != nil {
		return "", err
	}

	// Get diff
	changes, err := fromTree.Diff(toTree)
	if err != nil {
		return "", err
	}

	// Format diff
	var diff string
	for _, change := range changes {
		patch, err := change.Patch()
		if err != nil {
			continue
		}
		diff += patch.String()
	}

	return diff, nil
}
