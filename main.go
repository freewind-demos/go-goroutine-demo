package main

import (
	"fmt"
	"time"
)

// 演示 Go 语言的 Goroutine（轻量级线程）

// 普通的函数
func sayHello(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("%s: 第 %d 次问候\n", name, i+1)
		time.Sleep(100 * time.Millisecond)
	}
}

// 带参数的 goroutine
func worker(id int, jobs <-chan int, results chan<- int) {
	// jobs 是接收通道，results 是发送通道
	for j := range jobs {
		fmt.Printf("worker %d 开始处理任务 %d\n", id, j)
		time.Sleep(200 * time.Millisecond) // 模拟工作
		fmt.Printf("worker %d 完成任务 %d\n", id, j)
		results <- j * 2 // 发送结果
	}
}

func main() {
	// 启动 goroutine
	// 使用 go 关键字启动并发执行
	go sayHello("Alice")
	go sayHello("Bob")

	// 主 goroutine 继续执行
	fmt.Println("主 goroutine 继续执行")

	// 等待一段时间，让 goroutine 完成
	// 在实际应用中，应该使用 sync.WaitGroup
	time.Sleep(500 * time.Millisecond)

	// ========== 使用通道的工作池 ==========
	jobs := make(chan int, 100)
	results := make(chan int, 100)

	// 启动 3 个 worker goroutine
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// 发送 9 个任务
	for j := 1; j <= 9; j++ {
		jobs <- j
	}
	close(jobs) // 关闭通道

	// 收集结果
	for a := 1; a <= 9; a++ {
		<-results
	}

	// ========== goroutine 特点 ==========
	// 1. 由 Go 运行时管理，不是系统线程
	// 2. 非常轻量，创建成本低
	// 3. 共享内存（通过通道通信）
	// 4. 启动简单，使用 go 关键字

	fmt.Println("主函数结束")
}
