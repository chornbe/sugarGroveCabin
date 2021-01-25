package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"time"

	"github.com/stianeikeland/go-rpio"
)

var stopOnly bool = false
var startOnly bool = false
var monitorOnly bool = false
var RELAY_PIN = 18     // output, 5v positive to turn on first-stage relay
var sourceReady = true // all runs should include if sourceReady && ...

func main() {

	getFlags()

	err := rpio.Open()
	if nil != err {
		fmt.Println(err)
		os.Exit(1)
	}

	if stopOnly {
		setRelays(false)
		os.Exit(0)
	}

	if startOnly {
		setRelays(true)
		os.Exit(0)
	}

	app := "ps"
	appArg1 := "-e"

	cmd := exec.Command(app, appArg1)
	stdout, stderr := cmd.Output()

	if nil != stderr {
		fmt.Println(stderr)
		os.Exit(1)
	}

	fmt.Println(string(stdout))

	fmt.Println("watching water level")

	pctTwenty := [2]int{9, 10}   // level one of five sensors
	pctForty := [2]int{11, 12}   // level two of five sensors
	pctSixty := [2]int{13, 16}   // level three of five sensors
	pctEighty := [2]int{17, 19}  // level four of five sensors
	pctHundred := [2]int{20, 21} // level five of five sensors

	levels := [5][2]int{pctTwenty, pctForty, pctSixty, pctEighty, pctHundred}

	max := len(levels) * 20

	for true {

		var overallLevel = 0
		for i := 0; i < len(levels); i++ {
			fmt.Printf("i = %d\n", i)
			bankOne := levels[i][0]
			bankTwo := levels[i][1]

			bankOneInPin := rpio.Pin(bankOne)
			bankTwoInPin := rpio.Pin(bankTwo)

			bankOneInPin.Input()
			bankTwoInPin.Input()

			var levelSignal = int(bankOneInPin.Read())
			if 0 == levelSignal {
				levelSignal += int(bankTwoInPin.Read())
			}
			fmt.Printf("level signal is %d\n", levelSignal)

			if 0 < levelSignal {
				overallLevel = int(math.Max(float64(overallLevel), float64((i+1)*20)))
			}
		}

		if !monitorOnly {
			setRelays((max > overallLevel))
		} else {
			fmt.Println("Monitor only mode")
			if max > overallLevel {
				fmt.Println("Turning on relays")
			} else {
				fmt.Println("Not turning on relays")
			}
		}

		fmt.Printf("Overall value is %d\n", overallLevel)

		time.Sleep(100 * time.Millisecond)
	}

	rpio.Close()
}

func setRelays(onOff bool) {
	outPin := rpio.Pin(RELAY_PIN)
	outPin.Output()

	if onOff {
		outPin.High()
	} else {
		outPin.Low()
	}
}

func getFlags() {
	flag.BoolVar(&stopOnly, "s", false, "Cancel monitor and stop any output")
	flag.BoolVar(&startOnly, "g", false, "Force start output")
	flag.BoolVar(&monitorOnly, "m", false, "Monitor only; don't start up relays")
	flag.Parse()
}
