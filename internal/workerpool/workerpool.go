package workerpool

import (
	"context"
	"sync"
)

// Task представляет собой произвольную функцию, выполняемую в пуле.
type Task func()

// Pool — простой пул воркеров с возможностью динамического изменения размера.
type Pool struct {
	mu    sync.Mutex
	size  int
	tasks chan Task
	stop  chan struct{}
	wg    sync.WaitGroup
}

// New создаёт и запускает пул с указанным количеством воркеров.
func New(size int) *Pool {
	if size <= 0 {
		size = 1
	}
	p := &Pool{
		size:  size,
		tasks: make(chan Task),
		stop:  make(chan struct{}),
	}
	p.spawn(size)
	return p
}

// Submit добавляет задачу в очередь.
func (p *Pool) Submit(t Task) {
	select {
	case <-p.stop:
		return
	default:
	}
	p.wg.Add(1)
	p.tasks <- t
}

// SubmitCtx добавляет задачу с поддержкой отмены контекста.
func (p *Pool) SubmitCtx(ctx context.Context, t Task) {
	select {
	case <-p.stop:
		return
	case <-ctx.Done():
		return
	default:
	}

	p.wg.Add(1)
	for {
		select {
		case <-p.stop:
			p.wg.Done()
			return
		case <-ctx.Done():
			p.wg.Done()
			return
		case p.tasks <- t:
			return
		}
	}
}

// Resize изменяет количество воркеров.
func (p *Pool) Resize(newSize int) {
	if newSize <= 0 {
		newSize = 1
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	diff := newSize - p.size
	if diff == 0 {
		return
	}
	if diff > 0 {
		p.spawn(diff)
		p.size = newSize
		return
	}
	for i := 0; i < -diff; i++ {
		p.tasks <- nil
	}
	p.size = newSize
}

// Stop завершает работу пула, дожидаясь выполнения текущих задач.
func (p *Pool) Stop() {
	p.mu.Lock()
	select {
	case <-p.stop:
		p.mu.Unlock()
		return
	default:
	}
	close(p.stop)
	for i := 0; i < p.size; i++ {
		p.tasks <- nil
	}
	p.mu.Unlock()
	p.wg.Wait()
	close(p.tasks)
}

// Wait блокируется, пока все ранее поставленные задачи не будут выполнены.
func (p *Pool) Wait() {
	p.wg.Wait()
}

// spawn запускает n воркеров.
func (p *Pool) spawn(n int) {
	for i := 0; i < n; i++ {
		go func() {
			for task := range p.tasks {
				if task == nil {
					return
				}
				task()
				p.wg.Done()
			}
		}()
	}
}
