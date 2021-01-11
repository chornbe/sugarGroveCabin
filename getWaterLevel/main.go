package main

import "fmt"
import "github.com/stianeikeland/go-rpio"
import "os"
import "flag"
import "time"

var stopOnly bool = false
var startOnly bool = false
var monitorOnly bool = false

func main() {

	getFlags()
	
	err := rpio.Open()
	if nil != err {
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

	fmt.Println("watching water level")

	for true {
		pins := []int{21, 22, 23}
		signal := 0
		waterMessage := ""
		for i := 0; i < len(pins); i++ {
			pinnum := pins[i]
			inPin := rpio.Pin(pinnum)
			inPin.Input()
			signal += int(inPin.Read())
			switch signal {
			case 0:
				waterMessage = "there is no water"
			case 1:
				waterMessage = "there is a little water"
			case 2:
				waterMessage = "there is quite a bit of water"
			case 3:
				waterMessage = "the water is full"
			}
		}
		fmt.Println(waterMessage)

		if !monitorOnly {
			setRelays((len(pins) > signal))
		} else {
			fmt.Println("Monitor only mode")
			if len(pins) > signal {
				fmt.Println("Not turning on relays")
			}
		}

		time.Sleep( 1 * time.Second )
	}


	rpio.Close()
}

func setRelays(onOff bool) {
	outPin := rpio.Pin(18)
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
