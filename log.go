package mymodule

import (
	"context"

	"ssh2incus/pkg/log2"
)

var log *log2.Entry

func init() {
	log = log2.WithContext(context.TODO())
}
