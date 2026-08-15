package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go71/record"
	"example.com/go71/retainer"
)

func main() {
	v := record.RetentionRecord{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := retainer.Process(context.Background(), []record.RetentionRecord{v}, func(got record.RetentionRecord) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
