package log

import (
	"fmt"

	"github.com/google/uuid"
)

type Log struct {
	GlobalId uuid.UUID
}

func (l *Log) Init(id uuid.UUID) {
	l.GlobalId = id
}

func (l *Log) Print(msg string, args ...any) {
	fmt.Print("KV:: ")
	fmt.Printf("[%s] ", l.GlobalId.String())
	fmt.Printf(msg, args...)
	fmt.Printf("\n") // lol, for safer side
}

