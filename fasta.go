package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"strings"
)

func readSequenceWindow(path, recordMatch string, offset int64, limit int) (sequenceWindow, error) {
	if path == "" {
		return sequenceWindow{}, fmt.Errorf("fasta path must not be empty")
	}
	if offset < 0 {
		return sequenceWindow{}, fmt.Errorf("offset must be >= 0")
	}
	if limit <= 0 {
		return sequenceWindow{}, fmt.Errorf("window must be > 0")
	}

	file, err := os.Open(path)
	if err != nil {
		return sequenceWindow{}, err
	}
	defer file.Close()

	var reader io.Reader = file
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gz, err := gzip.NewReader(file)
		if err != nil {
			return sequenceWindow{}, err
		}
		defer gz.Close()
		reader = gz
	}

	return readSequenceWindowFrom(reader, recordMatch, offset, limit)
}

func readSequenceWindowFrom(reader io.Reader, recordMatch string, offset int64, limit int) (sequenceWindow, error) {
	buf := bufio.NewReader(reader)
	var record string
	var seen int64
	var bases []byte
	inRecord := false
	foundRecord := false

	for {
		line, err := buf.ReadString('\n')
		if err != nil && err != io.EOF {
			return sequenceWindow{}, err
		}
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, ">") {
			header := strings.TrimPrefix(line, ">")
			if foundRecord {
				break
			}
			inRecord = recordMatch == "" || strings.Contains(header, recordMatch)
			if inRecord {
				record = header
				foundRecord = true
			}
		} else if inRecord {
			for i := 0; i < len(line); i++ {
				base := normalizeBase(line[i])
				if base == 0 {
					continue
				}
				if seen < offset {
					seen++
					continue
				}
				if len(bases) < limit {
					bases = append(bases, base)
				}
				seen++
				if len(bases) >= limit {
					return sequenceWindow{record: record, offset: offset, bases: bases}, nil
				}
			}
		}

		if err == io.EOF {
			break
		}
	}

	if !foundRecord {
		if recordMatch == "" {
			return sequenceWindow{}, fmt.Errorf("no FASTA record found")
		}
		return sequenceWindow{}, fmt.Errorf("no FASTA record matched %q", recordMatch)
	}
	if len(bases) == 0 {
		return sequenceWindow{}, fmt.Errorf("no bases found at offset %d in %q", offset, record)
	}
	return sequenceWindow{record: record, offset: offset, bases: bases}, nil
}
