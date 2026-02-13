package main

import (
	"fmt"
	"time"
)

func worker(workerId int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Println("Worker", workerId, "started job", j)
		time.Sleep(time.Second)
		fmt.Println("Worker", workerId, "finished job", j)
		results <- j * 2 // multiply j by 2 to simulate work done
	}
}

func main() {
	const numJobs = 5

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	for a := 1; a <= numJobs; a++ {
		<-results
	}
	close(results)

	fmt.Println("Finished", numJobs, "jobs.")
}

/*
Requirements:
1) define a fixed number of jobs, jobs are just int for simplicity (jobId).
2) define a worker, which takes in a worker ID, a jobs channel and results channel.
3) the worker takes job from the jobs channel, processes the jobs and send them to the results channel. (sleep for 1 second to simulate processing)
4) close the job channel at the end
*/
