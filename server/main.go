package main

import (
	_ "time/tzdata"

	"github.com/stratedge/vaidya-nidhi-server/admin"
)

func main() {
	admin.Run()
}
