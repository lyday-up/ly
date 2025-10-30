package best

import (
	"log/slog"
	"sync"
)

type Concurrency struct {
	Limit      chan struct{}
	WaitHGroup sync.WaitGroup
}

func NewConcurrency(limit int) *Concurrency {
	return &Concurrency{
		Limit: make(chan struct{}, limit),
	}
}

func (c *Concurrency) Schedule(task func()) {
	c.WaitHGroup.Add(1)
	c.Limit <- struct{}{}
	go func() {
		defer Recover(
			func() {
				<-c.Limit
				c.WaitHGroup.Done()
			})
		task()
	}()
}

func (c *Concurrency) Wait() {
	c.WaitHGroup.Wait()
}

func Recover(cleans ...func()) {
	for _, clean := range cleans {
		clean()
	}
	if p := recover(); p != nil {
		slog.Error("panic: %v", p)
	}
}

type Group struct {
	WaitGroup sync.WaitGroup
}

func NewGroup() *Group {
	return &Group{}
}

func (g *Group) Run(task func()) {
	g.WaitGroup.Add(1)
	go func() {
		defer Recover(
			func() {
				g.WaitGroup.Done()
			})
		task()
	}()
}

func (g *Group) Wait() {
	g.WaitGroup.Wait()
}

type WorkGroup struct {
	Task  func()
	works int
}

func NewWorkGroup(task func(), works int) WorkGroup {
	return WorkGroup{
		Task:  task,
		works: works,
	}
}

func (w *WorkGroup) Start() {
	group := NewGroup()
	for i := 0; i < w.works; i++ {
		group.Run(w.Task)
	}
	group.Wait()
}
