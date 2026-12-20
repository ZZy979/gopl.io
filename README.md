# gopl.io
《Go程序设计语言》(The Go Programming Language)书中代码
* 本书网站：<https://www.gopl.io/>
* 源代码：<https://github.com/adonovan/gopl.io/>
* 笔记：<https://zzy979.github.io/posts/gopl-note-index/>

## 依赖
Go 1.25

## 运行方式
将本仓库克隆到$GOPATH/src目录中，目录结构如下：

```
$GOPATH/
  src/
    gopl.io/
      ch1/
        helloworld/
          main.go
        ...
  pkg/
    windows_amd64/
  bin/
    helloworld
    ...
```

在gopl.io目录中使用`go run`命令运行示例程序。例如：

```shell
$ go run gopl.io/ch1/helloworld
Hello, 世界
```

## 单元测试
在项目根目录中执行以下命令运行所有单元测试：

```shell
$ make test
```

运行单个章节的单元测试：

```shell
$ go test -v ch1
```

## 代码目录
### 第1章 入门
* [gopl.io/ch1/helloworld](ch1/helloworld/main.go) Hello World
* [gopl.io/ch1/echo1](ch1/echo1/main.go) 打印命令行参数1
* [gopl.io/ch1/echo2](ch1/echo2/main.go) 打印命令行参数2
* [gopl.io/ch1/echo3](ch1/echo3/main.go) 打印命令行参数3
* [gopl.io/ch1/exec1-1](ch1/exec1-1/main.go) 练习1.1
* [gopl.io/ch1/exec1-2](ch1/exec1-2/main.go) 练习1.2
* [gopl.io/ch1/exec1-3](ch1/exec1-3/main.go) 练习1.3
* [gopl.io/ch1/dup1](ch1/dup1/main.go) 查找重复的行1
* [gopl.io/ch1/dup2](ch1/dup2/main.go) 查找重复的行2
* [gopl.io/ch1/dup3](ch1/dup3/main.go) 查找重复的行3
* [gopl.io/ch1/exec1-4](ch1/exec1-4/main.go) 练习1.4
* [gopl.io/ch1/lissajous](ch1/lissajous/main.go) 李萨如图形
* [gopl.io/ch1/exec1-5](ch1/exec1-5/main.go) 练习1.5
* [gopl.io/ch1/fetch](ch1/fetch/main.go) 获取URL
* [gopl.io/ch1/exec1-7](ch1/exec1-7/main.go) 练习1.7~1.9
* [gopl.io/ch1/fetchall](ch1/fetchall/main.go) 并发获取URL
* [gopl.io/ch1/server1](ch1/server1/main.go) Web服务器1
* [gopl.io/ch1/server2](ch1/server2/main.go) Web服务器2
* [gopl.io/ch1/server3](ch1/server3/main.go) Web服务器3
* [gopl.io/ch1/exec1-12](ch1/exec1-12/main.go) 练习1.12

### 第2章 程序结构
* [gopl.io/ch2/boiling](ch2/boiling/main.go) 打印温度
* [gopl.io/ch2/ftoc](ch2/ftoc/main.go) 打印温度转换
* [gopl.io/ch2/echo4](ch2/echo4/main.go) 打印命令行参数4（支持标志）
* [gopl.io/ch2/tempconv0](ch2/tempconv0/celsius.go) 温度转换
* [gopl.io/ch2/tempconv](ch2/tempconv) 温度转换、练习2.1
* [gopl.io/ch2/cf](ch2/cf/main.go) 导入包
* [gopl.io/ch2/exec2-2](ch2/exec2-2/main.go) 练习2.2
* [gopl.io/ch2/popcount](ch2/popcount/main.go) 二进制位计数、练习2.3~2.5

### 第3章 基本数据类型
* [gopl.io/ch3/surface](ch3/surface/main.go) 绘制二元函数图像
* [gopl.io/ch3/exec3-1](ch3/exec3-1/main.go) 练习3.1~3.4
* [gopl.io/ch3/mandelbrot](ch3/mandelbrot/main.go) 曼德勃罗集
* [gopl.io/ch3/exec3-5](ch3/exec3-5/main.go) 练习3.5
* [gopl.io/ch3/basename1](ch3/basename1/main.go) 提取文件名1
* [gopl.io/ch3/basename2](ch3/basename2/main.go) 提取文件名2
* [gopl.io/ch3/comma](ch3/comma/main.go) 整数千位分隔符
* [gopl.io/ch3/printints](ch3/printints/main.go) 打印整数切片
* [gopl.io/ch3/exec3-10](ch3/exec3-10/comma.go) 练习3.10~3.11
* [gopl.io/ch3/exec3-12](ch3/exec3-12/anagram.go) 练习3.12
* [gopl.io/ch3/netflag](ch3/netflag/main.go) 网络标志位
* [gopl.io/ch3/exec3-13](ch3/exec3-13/consts.go) 练习3.13

### 第4章 复合类型
* [gopl.io/ch4/sha256](ch4/sha256/main.go) SHA256摘要
* [gopl.io/ch4/exec4-1](ch4/exec4-1/diff.go) 练习4.1
* [gopl.io/ch4/exec4-2](ch4/exec4-2/main.go) 练习4.2
* [gopl.io/ch4/rev](ch4/rev/main.go) 反转切片元素
* [gopl.io/ch4/append](ch4/append/main.go) append函数实现
* [gopl.io/ch4/nonempty](ch4/nonempty/main.go) 删除切片中的空串
* [gopl.io/ch4/exec4-3](ch4/exec4-3/reverse.go) 练习4.3
* [gopl.io/ch4/exec4-4](ch4/exec4-4/rotate.go) 练习4.4
* [gopl.io/ch4/exec4-5](ch4/exec4-5/unique.go) 练习4.5
* [gopl.io/ch4/exec4-6](ch4/exec4-6/squash.go) 练习4.6
* [gopl.io/ch4/exec4-7](ch4/exec4-7/reverse.go) 练习4.7
* [gopl.io/ch4/dedup](ch4/dedup/main.go) 去除重复的行
* [gopl.io/ch4/charcount](ch4/charcount/main.go) 字符出现次数
* [gopl.io/ch4/graph](ch4/graph/main.go) 有向图邻接表
* [gopl.io/ch4/exec4-8](ch4/exec4-8/main.go) 练习4.8
* [gopl.io/ch4/exec4-9](ch4/exec4-9/wordfreq.go) 练习4.9
* [gopl.io/ch4/treesort](ch4/treesort/sort.go) 用二叉树实现插入排序
* [gopl.io/ch4/embed](ch4/embed/main.go) 结构体嵌入
* [gopl.io/ch4/movie](ch4/movie/main.go) JSON编码和解码
* [gopl.io/ch4/github](ch4/github/search.go) GitHub Issue查询函数
* [gopl.io/ch4/issues](ch4/issues/main.go) GitHub Issue查询-文本表格
* [gopl.io/ch4/exec4-10](ch4/exec4-10/main.go) 练习4.10
* [gopl.io/ch4/xkcd](ch4/xkcd/main.go) 练习4.12
* [gopl.io/ch4/issuesreport](ch4/issuesreport/main.go) GitHub Issue查询-文本模板
* [gopl.io/ch4/issueshtml](ch4/issueshtml/main.go) GitHub Issue查询-HTML模板
* [gopl.io/ch4/autoescape](ch4/autoescape/main.go) HTML自动转义

### 第5章 函数
* [gopl.io/ch5/findlinks1](ch5/findlinks1/main.go) 查找超链接1
* [gopl.io/ch5/outline](ch5/outline/main.go) 打印HTML树结构
* [gopl.io/ch5/findlinks2](ch5/findlinks2/main.go) 查找超链接2
* [gopl.io/ch5/wait](ch5/wait/wait.go) 等待服务器响应
* [gopl.io/ch5/outline2](ch5/outline2/outline.go) 打印HTML树结构2
* [gopl.io/ch5/squares](ch5/squares/main.go) 打印平方数
* [gopl.io/ch5/toposort](ch5/toposort/main.go) 拓扑排序
* [gopl.io/ch5/links](ch5/links/links.go) 链接提取函数
* [gopl.io/ch5/findlinks3](ch5/findlinks3/findlinks.go) 查找超链接3
* [gopl.io/ch5/sum](ch5/sum/main.go) 变参求和函数
* [gopl.io/ch5/title1](ch5/title1/title.go) 打印HTML标题1
* [gopl.io/ch5/title2](ch5/title2/title.go) 打印HTML标题2
* [gopl.io/ch5/trace](ch5/trace/main.go) 跟踪函数调用
* [gopl.io/ch5/fetch](ch5/fetch/main.go) 获取URL
* [gopl.io/ch5/defer1](ch5/defer1/defer.go) panic示例1
* [gopl.io/ch5/defer2](ch5/defer2/defer.go) panic示例2
* [gopl.io/ch5/title3](ch5/title3/title.go) 打印HTML标题3

### 第6章 方法
* [gopl.io/ch6/geometry](ch6/geometry/geometry.go) 简单平面几何库
* [gopl.io/ch6/urlvalues](ch6/urlvalues/main.go) 使用`url.Values`
* [gopl.io/ch6/coloredpoint](ch6/coloredpoint/main.go) 结构体嵌入示例
* [gopl.io/ch6/intset](ch6/intset/intset.go) 位向量
