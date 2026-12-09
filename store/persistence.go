package store

import (
	"os"
)

/*
	file used to store the commands
*/
type Persistence struct {
	file *os.File
}

/*
	Open the persistent file in append mode, and create new if not exists.
*/
func NewAOF(filename string) (*Persistence, error) {
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &Persistence{
		file: file,
	}, nil
}

/*
	Append writes command to the AOF file.
	This command is written as a string followed by a newline char
*/
func (p *Persistence) Append(cmd string) error {
	_, err := p.file.WriteString(cmd + "\n")
	if err != nil {
		return err
	}

	return nil
}

/*
	close the file when the server is shutting down
*/
func (p *Persistence) Close() {
	p.file.Close()
}