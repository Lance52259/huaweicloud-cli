# ListClients

获取会话列表

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/clients`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --addr
    optional    string    query    按客户端连接地址过滤。
  --limit
    optional    integer    query    每页显示条数，最小值为1，最大值为1000，若不设置该参数，则为10.
  --node_id
    optional    string    query    节点ID。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， 偏移量大于等于0。
  --order
    optional    string    query    排序方式
  --sort
    optional    string    query    排序字段。
```

## 请求示例

1. 执行 `hcloud DCS ListClients --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListClients --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "addr": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "order": "value",
    "sort": "value"
  }
}
```

```bash
hcloud DCS ListClients --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  time
    string    数据更新时间
  clients.[N].id
    string    客户端ID
  clients.[N].addr
    string    客户端的地址和端口
  clients.[N].fd
    string    套接字所使用的文件描述符。
  clients.[N].name
    string    客户端的名称
  clients.[N].cmd
    string    最近一次执行的命令
  clients.[N].age
    integer    已连接时长（单位：秒）
  clients.[N].idle
    integer    空闲时长（单位：秒）
  clients.[N].db
    string    该客户端正在使用的数据库 ID
  clients.[N].flags
    string    客户端标志
  clients.[N].sub
    integer    已订阅频道的数量
  clients.[N].psub
    integer    已订阅模式的数量
  clients.[N].multi
    integer    在事务中被执行的命令数量
  clients.[N].qbuf
    integer    查询缓冲区的长度（单位为字节， 0 表示没有分配查询缓冲区）
  clients.[N].qbuf_free
    integer    查询缓冲区剩余空间的长度（单位为字节， 0 表示没有剩余空间）
  clients.[N].obl
    integer    输出缓冲区的长度（单位为字节， 0 表示没有分配输出缓冲区）
  clients.[N].oll
    integer    输出列表包含的对象数量（当输出缓冲区没有剩余空间时，命令回复会以字符串对象的形式被入队到这个队列里）
  clients.[N].omem
    integer    输出缓冲区和输出列表占用的内存总量
  clients.[N].events
    string    文件描述符事件
  clients.[N].network
    string    客户端所使用的网络类型。
  clients.[N].peer
    string    单机，主备和cluster实例地址和端口。
  clients.[N].user
    string    客户端用户。
  count
    integer    会话总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clients": [
    {
      "addr": "198.19.131.14:1637",
      "age": 376,
      "cmd": "info",
      "db": "0",
      "events": "r",
      "fd": "16",
      "flags": "N",
      "id": "11677",
      "idle": 376,
      "multi": 1,
      "name": "dcs",
      "network": "vpc",
      "obl": 0,
      "oll": 0,
      "omem": 0,
      "peer": "198.198.0.121:4058",
      "psub": 0,
      "qbuf": 0,
      "qbuf_free": 4,
      "sub": 0,
      "user": "dcs"
    }
  ],
  "count": 1,
  "time": "2023-06-15T03:10:01.332Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4957",
  "error_msg": "This operation is not allowed when the task is in the current state."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
