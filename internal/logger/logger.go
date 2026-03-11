package logger

import (
	"log"
	"os"
)

var (
	Info  = log.New(os.Stdout, "[INFO] ", log.LstdFlags|log.Lmsgprefix)
	Warn  = log.New(os.Stdout, "[WARN] ", log.LstdFlags|log.Lmsgprefix)
	Error = log.New(os.Stdout, "[ERROR] ", log.LstdFlags|log.Lmsgprefix)
)
