package main

//-------------------------------------------------------------

// выход по условию

// func worker(wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	counter := 0

// 	for {
// 		fmt.Println("work...")
// 		time.Sleep(300 * time.Millisecond)

// 		counter++

// 		if counter >= 5 {
// 			fmt.Println("close")
// 			return

// 		}
// 	}
// }

// func stopOnCondition() {
// 	wg := &sync.WaitGroup{}

// 	wg.Add(1)
// 	go worker(wg)

// 	wg.Wait()

// }

//-------------------------------------------------------------
// выход по закрытию канала

// func worker(ch chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for v := range ch {
// 		fmt.Println(v)
// 	}

// 	fmt.Println("worker close...")
// }

// func channelClose() {
// 	workerCh := make(chan int)
// 	wg := &sync.WaitGroup{}

// 	wg.Add(1)
// 	go worker(workerCh, wg)

// 	for i := 1; i <= 5; i++ {
// 		workerCh <- i
// 	}

// 	close(workerCh)
// 	wg.Wait()

// }

//-------------------------------------------------------------
// выход через канал уведомления

// func worker(stop <-chan struct{}, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	for {
// 		select {
// 		case <-stop:
// 			fmt.Println("stop")
// 			return
// 		default:
// 			fmt.Println("work...")
// 			time.Sleep(300 * time.Millisecond)
// 		}
// 	}
// }

// func channelStop() {
// 	workerStop := make(chan struct{})
// 	wg := &sync.WaitGroup{}

// 	wg.Add(1)
// 	go worker(workerStop, wg)

// 	time.Sleep(3 * time.Second)
// 	close(workerStop)
// 	wg.Wait()
// }

//-------------------------------------------------------------
// выход по контексту

// func worker(ctx context.Context, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for {
// 		select {
// 		case <-ctx.Done():
// 			fmt.Println("close")
// 			return
// 		default:
// 			fmt.Println("work...")
// 			time.Sleep(300 * time.Millisecond)
// 		}
// 	}
// }

// func stopByContext() {
// 	ctx, cancel := context.WithCancel(context.Background())
// 	wg := &sync.WaitGroup{}

// 	wg.Add(1)
// 	go worker(ctx, wg)

// 	time.Sleep(3 * time.Second)
// 	cancel()
// 	wg.Wait()
// }

//-------------------------------------------------------------
//выход с Goexit

// func worker(wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	defer fmt.Println("close")

// 	for i := 1; i <= 5; i++ {
// 		fmt.Println("work...")
// 		time.Sleep(300 * time.Millisecond)
// 	}

// 	runtime.Goexit()
// }

// func goexit() {
// 	wg := &sync.WaitGroup{}

// 	wg.Add(1)
// 	go worker(wg)

// 	wg.Wait()
// }

//-------------------------------------------------------------

func main() {
	// stopOnCondition()
	// channelClose()
	// channelStop()
	// stopByContext()
	// goexit()
}
