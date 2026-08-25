package config

import (
	"bufio"
	"errors"
	"io"
	"os"
)

type ReadCloser interface {
	io.Reader
	io.Closer
}

type Source interface{ Open() (ReadCloser, error) }

type FileSource struct{ Path string }

func (s FileSource) Open() (ReadCloser, error) { return os.Open(s.Path) }

func readSource(source Source) (fileConfig, error) {
	reader, err := source.Open()
	if err != nil {
		return fileConfig{}, err
	}
	scanner := bufio.NewScanner(reader)
	parsed := scanLines(scanner)
	scanErr := scanner.Err()
	closeErr := reader.Close()
	if scanErr != nil || closeErr != nil {
		return fileConfig{}, errors.Join(scanErr, closeErr)
	}
	return parsed, nil
}
