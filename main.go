package main

import (
	"imload/routing"
)

func main() {
	router := &routing.Router{}
	router.Init()

	router.Start()
}
