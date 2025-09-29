package main

import "github.com/haskekareem/sauri"

type Application struct {
	App *sauri.Sauri
}

func main() {
	s := InitApp()
	s.AppSauri.ListenAndServe()

}
