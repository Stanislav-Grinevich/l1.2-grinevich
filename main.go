package main

import (
	"fmt"
	"sync"
)

func main() {
	nums := []int{2, 4, 6, 8, 10}

	// waitgroup ждёт завершения всех горутин
	var wg sync.WaitGroup

	for _, n := range nums {
		//счетчик увеличивается
		wg.Add(1)

		// запускается горутина для каждого числа
		go func(x int) {
			defer wg.Done()
			sq := x * x
			fmt.Printf("%d^2 = %d\n", x, sq)
		}(n)
	}

	// код ждёт, пока все горутины закончат работу
	wg.Wait()
}
