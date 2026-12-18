# learn

Go 语言学习笔记仓库：按主题拆分目录，每个主题下都有一个可独立运行的 `main.go` 小示例（部分示例位于带 `go.mod` 的子目录中），代码中附带大量中文注释，记录语法要点、使用方式以及与 Java 等语言的对比。

## 环境要求

- Go 1.24 及以上（`16.泛型` 需 Go 1.18+，`21.并发` 的 pipeline 示例使用 `math/rand/v2` 需 Go 1.22+，`23.测试` 的基准测试使用 `b.Loop()` 需 Go 1.24+）
- 仓库根目录没有 `go.mod`，前 17 章大多可直接 `go run` 单个文件
- 从第 18 章开始，大多数示例都是各自独立的 module（含 `go.mod`），需在对应目录下 `go run .` 运行
- `31.定时器` 依赖第三方库 `github.com/robfig/cron/v3`，首次运行需联网下载（或使用代理）

## 目录

| 序号 | 章节 | 主要内容 |
| ---- | ---- | ---- |
| -1 | [数据结构与算法](./-1.数据结构与算法/algo/main.go) | 泛型实现的数据结构：单链表与反转、栈、队列、双端队列、括号匹配、并发安全的 `SafeMap`（独立 module：`github.com/keqing1314/algo`） |
| 0 | [编译](./0.编译/编译过程) | Go 编译过程笔记：词法分析、语法分析、类型检查、中间代码生成、机器码生成（纯文档，无可运行代码） |
| 1 | [基础语法](./1.基础语法/main.go) | 包导入、可见性规则、标识符、函数、`if` 语法与代码风格 |
| 2 | [数据类型](./2.数据类型/main.go) | 布尔、整型、浮点、复数、字符与派生类型 |
| 3 | [常量](./3.常量/main.go) | `const` 声明、常量表达式、`iota` |
| 4 | [变量](./4.变量/main.go) | `var` 声明、类型推断、包级与函数级作用域、零值 |
| 5 | [输入输出](./5.输入输出/main.go) | 标准输入、标准输出、标准错误 |
| 6 | [条件控制](./6.条件控制/main.go) | `if/else`、`switch`、`select` |
| 7 | [循环控制](./7.循环控制/main.go) | 唯一的循环关键字 `for` 及其各种写法、`break`/`continue` |
| 8 | [切片](./8.切片/main.go) | 数组、切片、扩容、`append`/`copy`、常见陷阱 |
| 9 | [字符串](./9.字符串/main.go) | 字符串与字节序列、遍历、拼接、转换、拷贝 |
| 10 | [映射表](./10.映射表/main.go) | `map` 的声明、增删改查、遍历与无序性 |
| 11 | [指针](./11.指针/main.go) | 取地址 `&`、解引用 `*`、指针的限制 |
| 12 | [函数](./12.函数/main.go) | 函数声明、多返回值、匿名函数、函数类型、`defer`、闭包与回调 |
| 13 | [结构体](./13.结构体/main.go) | 结构体定义、字段、嵌入组合、结构体标签 |
| 14 | [方法](./14.方法/main.go) | 方法与函数的区别、接收者、值接收者与指针接收者 |
| 15 | [接口](./15.接口/main.go) | 隐式实现、多类型实现、空接口、与 Java/C++ 的对比 |
| 16 | [泛型](./16.泛型/main.go) | 泛型动机、泛型切片与 Stack、类型集（并集/交集、`~`） |
| 17 | [类型](./17.类型/main.go) | 静态强类型、类型后置、`type` 声明与别名、显式类型转换、类型断言 |
| 18 | [错误](./18.错误/main.go) | 错误作为返回值、`errors.New`/`fmt.Errorf`、自定义错误、错误链（`Unwrap`/`Is`/`As`）、`panic`/`recover`/`Fatal` |
| 19 | [文件](./19.文件/filedemo/main.go) | `os`/`io`/`fs` 标准库、打开与读写文件、复制、重命名、删除、目录操作 |
| 20 | [反射](./20.反射/reflect/main.go) | 空接口与反射、`reflect.Type`/`reflect.Value`、`Kind` 与类型判断、通过指针修改值、函数调用、结构体字段/标签/方法、动态创建值 |
| 21 | [并发](./21.并发/concurrency/main.go) | 并发概述、goroutine、channel、同步原语、context、fan-in/fan-out、pipeline、并发错误包装，详见 `21.并发/concurrency` 下各子目录 |
| 22 | [模块](./22.模块/module/main.go) | Go Modules：GOPROXY 代理配置、`go get`/`go install`、`go.mod`/`go.sum`、常用 `go mod` 命令、模块缓存与校验 |
| 23 | [测试](./23.测试/test/main.go) | `go test` 用法与常用参数、单元测试、基准测试、示例测试（`Output` 注释）、子测试（`t.Run`）、`t.Helper`/`t.Cleanup` |
| 24 | [nil](./24.nil/main.go) | `nil` 的零值规则、引用类型与接口的 `nil` 判断陷阱、反射视角下的类型与值 |
| 25 | [defer](./25.defer/main.go) | `defer` 资源释放、后进先出执行顺序、`runtime._defer` 结构与堆/栈分配、open-coded 优化、`defer` 与具名返回值的执行时机 |
| 26 | [panic](./26.panic/main.go) | `panic` 触发场景、`recover` 捕获与恢复、`panic`/`recover` 与 `defer` 的配合、`_panic` 运行时结构 |
| 27 | [slice](./27.slice/main.go) | 切片底层结构（array/len/cap）、共享底层数组、`makeslice`、扩容策略与 size class 对齐 |
| 28 | [map](./28.map/main.go) | `map` 底层结构 `hmap`/`bmap`、哈希桶与溢出桶、字段含义与扩容机制 |
| 29 | [chan](./29.chan/main.go) | `channel` 运行时结构 `hchan`、环形缓冲区、收发等待队列、通信与同步 |
| 30 | [cond](./30.cond/main.go) | `sync.Cond` 条件变量：结合锁使用、`Wait`/`Signal`，生产者-消费者示例 |
| 31 | [定时器](./31.定时器/main.go) | `time.Timer`（`Stop`/`Reset`）、`time.Ticker`、`time.After`，以及生产环境常用的 `cron` 库定时任务 |
| 32 | [init初始化](./32.init初始化/main.go) | `init` 函数的执行时机与顺序：依赖包优先初始化、同一包/文件内多个 `init` 按声明顺序执行 |

## 运行示例

根目录没有 `go.mod` 的章节，可以直接在仓库根目录运行单个文件：

```bash
go run ".\1.基础语法\main.go"
```

或进入章节目录后运行：

```bash
cd 1.基础语法
go run main.go
```

带 `go.mod` 的章节是独立 module，需要进入对应目录后按模块运行：

```bash
cd 19.文件\filedemo
go run .
```

目前包含 `go.mod` 的目录：

- `-1.数据结构与算法/algo`
- `15.接口/iface`、`18.错误/error`、`19.文件/filedemo`、`20.反射/reflect`
- `21.并发/concurrency` 及其子目录 `channel`、`context`、`fanIn_fanOut`、`goroutine`、`pipeline`、`sync`、`wrap_error`
- `22.模块/module`、`23.测试/test`、`24.nil`、`25.defer`、`26.panic`、`27.slice`、`28.map`、`29.chan`、`30.cond`、`31.定时器`、`32.init初始化`

`23.测试/test` 的测试需要在该目录下用 `go test` 运行：

```bash
cd 23.测试\test
go test -v ./...
go test -bench=. ./test
```

> `19.文件/filedemo` 的示例使用相对路径读写同目录下的测试文件，必须在 `filedemo` 目录内运行。
>
> `31.定时器` 运行后会一直阻塞等待 cron 任务（每天 3:00 执行），验证后可按 `Ctrl+C` 退出。

## 说明

- 本仓库的内容**仍在持续完善中**，后续会继续补充。
- 示例输出多使用 `log` 包，日志会带上时间戳并输出到标准错误，属于正常现象。
- [15.接口/epic](./15.接口/epic/epic.go) 是一个演示用的子包（`package epic`）。由于仓库根目录没有 `go.mod`，`15.接口/main.go` 中引用该包的代码以注释形式保留，另提供了独立 module `15.接口/iface` 可运行接口相关示例。
- [0.编译](./0.编译/编译过程) 目录为纯文字笔记，不包含可执行示例。
- 各章示例彼此独立，可单独阅读和运行，建议按目录序号顺序学习。
