package tests

import (
	"github.com/goravel/framework/testing"

	"bangkaliandra/bootstrap"
)

func init() {
	bootstrap.Boot()
}

type TestCase struct {
	testing.TestCase
}
