package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

func policyDirectoryFile(confined *os.Root, root, name string, entry fs.DirEntry) (string, error) {
	file, err := openPolicyDirectoryFile(confined, root, name, entry)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()

	// Asked of the open file, not of its name, so it describes what is read
	// even if the name is pointed elsewhere in the meantime.
	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to read policy file: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("policy file %s is a link to a directory, which is not followed: "+
			"the directory's files are sent under their own paths", name)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("policy file %s is not a regular file, so it cannot be sent", name)
	}
	if info.Size() > serverPolicyMaxBytes {
		return "", fmt.Errorf("policy file %s is %d bytes, over the %d byte limit of a policy bundle",
			name, info.Size(), serverPolicyMaxBytes)
	}

	// A file can grow after its size is read.
	source, err := io.ReadAll(io.LimitReader(file, serverPolicyMaxBytes+1))
	if err != nil {
		return "", fmt.Errorf("failed to read policy file: %w", err)
	}
	if len(source) > serverPolicyMaxBytes {
		return "", fmt.Errorf("policy file %s is over the %d byte limit of a policy bundle",
			name, serverPolicyMaxBytes)
	}
	return string(source), nil
}

func openPolicyDirectoryFile(confined *os.Root, root, name string, entry fs.DirEntry) (*os.File, error) {
	file, err := confined.OpenFile(name, policyFileOpenFlags, 0)
	switch {
	case err == nil:
		return file, nil
	case entry.Type().IsRegular():
		return nil, fmt.Errorf("failed to read policy file: %w", err)
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("policy file %s is a link to a file that does not exist", name)
	default:
		return nil, fmt.Errorf("policy file %s cannot be followed to a file inside --path %s: %w", name, root, err)
	}
}
