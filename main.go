package main

import (
	"encoding/json"
	"github-stats/helpers"
	"log"
	"os"
	"time"
)

func main() {
	token, user := os.Getenv("ACCESS_TOKEN"), os.Getenv("GITHUB_USERNAME")
	if token == "" || user == "" {
		log.Fatal("Set ACCESS_TOKEN and GITHUB_USERNAME")
	}
	s, err := helpers.FetchStats(token, user, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile("stats.json", append(b, '\n'), 0644); err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile("stats-static.svg", []byte(helpers.GenerateStaticSVG(s)), 0644); err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile("stats.svg", []byte(helpers.GenerateSVG(s)), 0644); err != nil {
		log.Fatal(err)
	}
}
