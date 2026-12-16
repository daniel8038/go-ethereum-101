# Go channel（chan）用法

本课用 `SubscribeNewHead` 订阅新区块：节点往 channel 里推 `*types.Header`，你的代码从 channel 里取。

## 是什么

channel = **goroutine 之间传数据的管道**。

```go
ch := make(chan *types.Header) // 无缓冲
ch := make(chan int, 10)       // 有缓冲，容量 10
```

| | 无缓冲 `make(chan T)` | 有缓冲 `make(chan T, n)` |
|--|---------------------|-------------------------|
| 发送 | 必须有人在收，否则阻塞 | 没满可以先放进去 |
| 接收 | 必须有人在发，否则阻塞 | 有数据就取，空了才阻塞 |

本课用无缓冲即可：有新块才推，有人收才继续。

## 基本操作

```go
ch := make(chan int)

// 发送
ch <- 1

// 接收
v := <-ch
v, ok := <-ch // ok=false 表示 channel 已关闭且空了

// 关闭（通常由发送方关闭）
close(ch)
```

规则：

- **只由发送方 `close`**，接收方不要关
- 往已关闭的 channel 发送会 panic
- 从已关闭的 channel 还能把剩余数据读完，再读得到零值且 `ok=false`

## 和本课代码的对应

```go
headersChan := make(chan *types.Header)

// 库在内部某个 goroutine 里大致做：headersChan <- header
sub, err := client.SubscribeNewHead(context.Background(), headersChan)

for {
	select {
	case err := <-sub.Err():      // 订阅出错
		log.Fatal(err)
	case header := <-headersChan: // 来了一个新区块头
		fmt.Println(header.Number.String())
	}
}
```

- `SubscribeNewHead`：**生产者**（往 `headersChan` 写）
- 你的 `for + select`：**消费者**（从 channel 读）
- `sub.Err()` 也是一个 channel：订阅断开/出错时会收到 error

## `select`

同时等多个 channel，哪个先到处理哪个：

```go
select {
case v := <-ch1:
	// 处理 ch1
case v := <-ch2:
	// 处理 ch2
case ch3 <- x:
	// 能发送时走这里
default:
	// 可选：都不就绪就立刻走这里（非阻塞）
}
```

没有 `default` 时，所有 case 都没数据就会 **阻塞等待**——订阅场景正需要这样。

## 常见写法速查

```go
// 1. 一直读到 channel 关闭
for v := range ch {
	fmt.Println(v)
}

// 2. 带超时
select {
case v := <-ch:
	_ = v
case <-time.After(5 * time.Second):
	fmt.Println("timeout")
}

// 3. 用 context 取消
select {
case v := <-ch:
	_ = v
case <-ctx.Done():
	return ctx.Err()
}
```

## 小结（对本课）

1. `make(chan *types.Header)` 建管道  
2. 交给 `SubscribeNewHead`，由它往里塞区块头  
3. `select` 同时听「新区块」和「订阅错误」  
4. 订阅类 API 几乎都是：**你提供 channel，库帮你写，你负责读**
