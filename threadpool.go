package threadPool

import "sync"

type Job func()

type Pool struct {
	jobQueue chan Job
	wg       sync.WaitGroup
}

func New(workers, queueCap int) *Pool {
	pool := &Pool{
		jobQueue: make(chan Job, queueCap),
	}

	for range workers {
		go pool.worker()
	}

	return pool
}

func (pool *Pool) worker() {
	for job := range pool.jobQueue {
		job()
		pool.wg.Done()
	}
}

func (pool *Pool) AddJob(job Job) {
	pool.wg.Add(1)
	pool.jobQueue <- job
}

func (pool *Pool) Wait() {
	pool.wg.Wait()
}

func (pool *Pool) Close() {
	close(pool.jobQueue)
}
