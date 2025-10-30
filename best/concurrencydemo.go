package best

import (
	"fmt"
	"time"
)

func ConcurrencyDemo() {
	c := NewConcurrency(3)
	for range 100 {
		c.Schedule(func() {
			fmt.Println(time.Now().Format("2006-01-02 15:04:05"))
			time.Sleep(1 * time.Second)
		})
	}
}

func GroupDemo() {
	group := NewGroup()
	group.Run(InitMysql)
	group.Run(InitRedis)
	group.Run(InitEtcd)
	group.Wait()
}

func InitMysql() {}

func InitRedis() {}

func InitEtcd() {}

func WorkGroupQueue() {
	messageQueue := make(chan string, 100)

	go func() {
		for i := 0; i < 100; i++ {
			messageQueue <- fmt.Sprintf("message %d", i)
		}
		close(messageQueue)
	}()

	wg := NewWorkGroup(func() {
		for message := range messageQueue {
			fmt.Println(message)
			time.Sleep(10 * time.Millisecond)
		}
	}, 5)

	wg.Start()

}

func WorkGroupInitResource() {
	resources := []string{"mysql", "redis", "etcd"}
	index := 0

	wg := NewWorkGroup(func() {
		for index < len(resources) {
			resource := resources[index]
			index++
			InitResources(resource)
		}
	}, 3)
	wg.Start()
}

func InitResources(resource string) {}

func WorkgroupCrawlWebsites(urls []string) {
	urlChan := make(chan string, len(urls))
	for _, url := range urls {
		urlChan <- url
	}
	close(urlChan)

	wg := NewWorkGroup(func() {
		for url := range urlChan {
			CrawlWebsite(url)
		}
	}, 10)
	wg.Start()
}

func CrawlWebsite(url string) {}
