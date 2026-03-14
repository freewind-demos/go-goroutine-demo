# Go Goroutine Demo

## 简介

演示 Go 语言中的轻量级线程 Goroutine 的使用。

## 基本原理

Goroutine 是 Go 运行时管理的轻量级线程，创建成本极低。启动方式简单：go 函数。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-goroutine-demo
go run main.go
```

## 教程

### 启动 Goroutine

```go
// 启动并发执行
go sayHello("Alice")

// 带参数的 goroutine
go func(name string) {
    fmt.Println("Hello", name)
}("Bob")
```

### 工作池模式

```go
jobs := make(chan int, 100)
results := make(chan int, 100)

// 启动 worker
for w := 1; w <= 3; w++ {
    go worker(w, jobs, results)
}
```

### 要点

1. 使用 go 关键字启动
2. 非常轻量，创建成本低
3. 通过通道通信
4. 使用 sync.WaitGroup 等待完成
