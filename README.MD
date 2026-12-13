# 简约的七牛文件上传页面

简约且简单，用于上传图片与文本，管理历史图片。

你是否使用七牛上传了不少图片，却发现找回以前上传的历史图片非常困难？ 所以写了个web用来管理七牛的图片系统


----

* 主要因为手机app端七牛没有上传的客户端，并且自己的电脑多操作系统，最方便的办法是通过浏览器上传文件，随时随地只要能联网就可以上传文件，并返回图片或者文件在服务器的URL。

上传图片首页
![20211204160053.png](https://s2.loli.net/2021/12/04/rsiKQg49je8yEM2.png)

历史图片浏览与管理 删除曾经上传图片
[![b4JqKA.png](https://s1.ax1x.com/2022/03/10/b4JqKA.png)](https://imgtu.com/i/b4JqKA)

文本复制器

[![b4YCvj.png](https://s1.ax1x.com/2022/03/10/b4YCvj.png)](https://imgtu.com/i/b4YCvj)

[![bIXEGj.png](https://s1.ax1x.com/2022/03/11/bIXEGj.png)](https://imgtu.com/i/bIXEGj)

这个主要为了便于手机和电脑同步一些碎片化的信息，如果在没有网页微信的情况下，手机和电脑共享粘贴板。



## 使用方法：

首先配置七牛存储的AK，SK值，为了安全起见，存入到本地或者服务器的环境变量

Linux

```
export qiniu_access_key='xxxxxxxxxxx'
export qiniu_secret_key='xxxxxxxxxxx'
export qiniu_bucket='bucket名字'
export qiniu_space='你的域名空间'
```

Windows:

百度如何添加环境变量即可

----
* 修改机房设置：
```bigquery
this.cfg.Zone = &storage.ZoneHuanan // 默认用的华南地区，其他地区的需要在这里改
```

* 数据库配置文件
```js
service/config.json
{
  "username": "root",
  "password": "",
  "host": "127.0.0.1",
  "port": 2306,
  "db": "db"
}
```

### 运行

Linux 构建并启动（需要 Go、gcc、pkg-config 和 libxml2 开发库）：

```bash
# Debian / Ubuntu 安装构建依赖
sudo apt install build-essential pkg-config libxml2-dev util-linux iproute2 python3
# 先配置 service/config.json 和上文的七牛环境变量
bash build.sh         # 编译成功后停止旧进程，用 nohup 后台启动
bash build.sh build   # 仅构建，输出 ./qiniu
bash build.sh start   # 后台启动已有程序，已运行时跳过
bash build.sh run     # 构建并前台启动，Ctrl+C 停止
```

脚本可从任意目录调用，自动切换到项目目录。`service/config.json` 除数据库字段外还需配置 `HttpPort`（监听端口）和 `AuthPassword`（访问密码）。低于 1024 的端口需要相应权限，普通用户可使用 8080。启动时保留环境变量，`GIN_MODE` 默认使用 `release`。

请用运行服务的同一用户部署。脚本用 Python 3 读取 `HttpPort`，用 `ss` 查找监听进程，并通过 `/proc` 核对项目归属。默认部署会向旧进程发送 SIGTERM，10 秒后同一进程仍在监听时会发送 SIGKILL。端口仍被占用或无法确认进程归属时，脚本打印监听信息并退出。后台启动后，脚本最多等待 10 秒，确认新 PID 已监听配置端口才报告成功。

后台标准输出和错误按启动日期追加到项目根目录的 `qiniu_logYYYY-MM-DD.txt`，跨天运行时继续使用同一文件。

请求审计自动写入 `log/audit.log`，同时输出到控制台，每行一条 JSON。
每次 HTTP 请求记录时间、连接来源 IP、路由、方法、状态码和耗时；每次密码验证额外记录成功或失败，包括返回 HTTP 200 的失败。
同一来源 IP 在 5 分钟内累计失败 5 次起，每次失败标记 `suspected_brute_force`，不合并、不采样、不自动封禁。
密码验证日志的 `password` 字段记录用户提交的明文密码（成功和失败均记录），也会输出到控制台；请限制日志文件和控制台日志的访问权限。日志不记录其他请求正文或查询参数；IP 使用直接连接地址，反向代理部署时会显示代理 IP。
日志以追加方式写入，请按部署环境配置日志轮转和保存期限。告警计数保存在进程内，重启后重新计算。

```go
go run main.go
```

默认使用80端口访问。打开浏览器，输入网址：localhost即可。

* build编译
```bigquery
go build -o "qiniu"
运行：
./qiniu
```
欢迎关注交流。



