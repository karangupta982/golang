package main

import "sync"

// import (
// 	"fmt"
// 	"strconv"

// 	"sync"
// )

// func worker(i int, jobs <-chan int, res chan<- string , wg *sync.WaitGroup){
// 	defer wg.Done()

// 	for job := range jobs{
// 		fmt.Printf("job processed by workerId %d and job no %d\n",i, job)
// 		responseMessage := "job Completed" + strconv.Itoa(job)
// 		res <- responseMessage
// 	}
// }

// func main(){
// 	var wg sync.WaitGroup

// 	var jobs = make(chan int)
// 	var res = make(chan string)

// 	for i := 0; i < 3; i++ {
// 		wg.Add(1)
// 		go worker(i, jobs, res, &wg)
// 	}

// 	arr := []string{}
// 	for j := 0; j < 12; j++ {
// 		jobs <- j
// 		arr = append(arr, <-res)
// 	}

// 	close(jobs)

// 	wg.Wait()

// 	fmt.Println("RESPONSE covered")
// 	for val := range arr{
// 		fmt.Printf("response %d", val)
// 	}

// }

// If you don't use a WaitGroup, the background goroutines will not finish their jobs.
// Here is what actually happens:

// When the main() function reaches its end (or os.Exit() is called), the Go program immediately terminates.

// When the main process dies, the operating system reclaims all its memory and kills all active goroutines instantly—whether they are halfway through a job or haven't started yet.

// The WaitGroup is needed to block the main function from exiting until every single worker has finished processing its last job.

// Without it, main() would race past the worker creation, close the jobs channel, and exit immediately, resulting in zero jobs actually getting processed (or at best, a few random ones before the program shuts down).


type result struct {
	job int
	ans int
}

func worker(id int, jobs <-chan int, wg *sync.WaitGroup, results chan<- result){
	defer wg.Done()
	
	for jobItem := range jobs{
		results <- result{
			job: jobItem,
			ans: jobItem*jobItem,
		}
	}
}

func main(){
	var wg sync.WaitGroup
	jobs := make(chan int)

	results := make(chan result)

	for i:=1;i<=3;i++{
		wg.Add(1)
		go worker(i,jobs,&wg, results)
	}

	for j:=1;j<=15;j++{
		jobs <- j
	}
	close(jobs)

	wg.Wait()

	mpp := map[int]int{}
	for result:= range results {
		mpp[result.job] = result.ans 
	}
}