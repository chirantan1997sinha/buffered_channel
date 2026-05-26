package main

import "fmt"

func main() {
	ch := make(chan int, 4)

	go func() {
		ch <- 1
		ch <- 2
		ch <- 3
		ch <- 4
		ch <- 5
		close(ch)
	}()

	for num := range ch {
		fmt.Println(num)
	}

}

/*

This creates a buffered channel with capacity = 4.

That means:

channel can store 4 values without receiver
sending 5th value blocks until receiver reads something

using this
for num := range ch {
		fmt.Println(num)
	}
it starts receiving.

Output : 
1
2
3
4
5
*/
