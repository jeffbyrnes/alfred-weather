package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"time"

	"github.com/jason0x43/go-alfred"
)

var cacheFile string
var workflow alfred.Workflow

var cache struct {
	Weather       Weather
	Time          time.Time
	Service       string
	Location      Location
	LocationQuery string
}

var dlog = log.New(os.Stderr, "[weather] ", log.LstdFlags)

func main() {
	var err error

	if workflow, err = alfred.OpenWorkflow(".", true); err != nil {
		fmt.Printf("Error: %s", err)
		os.Exit(1)
	}

	workflow.UpdateIcon = "notice.png"

	config = loadConfig(path.Join(workflow.DataDir(), "config.json"))
	cacheFile = path.Join(workflow.CacheDir(), "cache.json")

	dlog.Println("Using cache file", cacheFile)

	if err := alfred.LoadJSON(cacheFile, &cache); err == nil {
		dlog.Println("loaded cache")
	}

	commands := []alfred.Command{
		DailyCommand{},
		HourlyCommand{},
		RefreshCommand{},
	}

	workflow.Run(commands)
}
