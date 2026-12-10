package gitview

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/go-git/go-billy/v5/osfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/cache"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/filesystem"
)

func initializeRepoAndCommit(repoPath string, commitsNumber int) (*git.Repository, *git.Worktree, error) {
	// the repo worktree filesystem. It has to be osfs so that we can give it a path
	fs := osfs.New(repoPath)
	// the filesystem for git database
	storerFS := osfs.New(filepath.Join(repoPath, ".git"))
	storer := filesystem.NewStorage(storerFS, cache.NewObjectLRUDefault())
	// initialize the git repo at the filesystem "fs" and using "storer" as the git database
	repo, err := git.Init(storer, fs)
	if err != nil {
		return repo, nil, err
	}

	w, err := repo.Worktree()
	if err != nil {
		return repo, nil, err
	}

	for i := 1; i <= commitsNumber; i++ {
		if err := addFixtureCommit(w, i); err != nil {
			return repo, w, err
		}
	}
	return repo, w, nil
}

func addFixtureCommit(worktree *git.Worktree, number int) error {
	path := fmt.Sprintf("file-%d.txt", number)
	file, err := worktree.Filesystem.Create(path)
	if err != nil {
		return err
	}
	_, writeErr := file.Write([]byte("this is a dummy line"))
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if _, err := worktree.Add(path); err != nil {
		return err
	}
	// Fixture commits need the same identity even on machines without Git config.
	author := &object.Signature{
		Name:  "Git View Fixture",
		Email: "gitview-fixture@example.invalid",
		When:  time.Date(2024, time.January, 1, 0, 0, number, 0, time.UTC),
	}
	_, err = worktree.Commit(fmt.Sprintf("Added file %d", number), &git.CommitOptions{Author: author})
	return err
}
