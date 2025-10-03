package main

import (
	"fmt"
)

// "os"

func SingleHash(in, out chan interface{}) {

}

func MultiHash(in, out chan interface{}) {

}

func CombineResults(in, out chan interface{}) {

}

func ExecutePipeline(jobs ...job) {
	// in, out := os.Stdin, os.Stdout
	var chanIn, chanOut chan interface{}
	for _, j := range jobs {
		j(chanIn, chanOut)
		chanIn = chanOut
	}
	fmt.Println(jobs)

}
