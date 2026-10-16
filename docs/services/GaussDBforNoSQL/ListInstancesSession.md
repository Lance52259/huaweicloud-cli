# ListInstancesSession

获取节点会话列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redis/nodes/{{node_id}}/sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    节点ID。
  --addr_prefix
    optional    string    query    用户端地址前缀匹配字符串。完整的地址由ip和端口号组成。不传默认查询所有。
  --limit
    optional    integer    query    分页查询页数。不传该参数时，默认每页50条实例节点连接信息，最大100条。
  --offset
    optional    integer    query    索引位置，偏移量。取值大于或等于0。不传该参数时，查询偏移量默认为0，表示从最新创建的实例节点连接开始查询。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListInstancesSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListInstancesSession --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "addr_prefix": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ListInstancesSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    符合查询条件的总会话数。
  sessions.[N].addr
    string    客户端的地址和端口。
  sessions.[N].id
    string    会话id。
  sessions.[N].name
    string    连接名。
  sessions.[N].cmd
    string    最近一次执行的命令。
  sessions.[N].age
    string    以秒计算的已连接时长。
  sessions.[N].idle
    string    以秒计算的空闲时长。
  sessions.[N].db
    string    该客户端正在使用的数据库 ID。
  sessions.[N].fd
    string    套接字所使用的文件描述符。
  sessions.[N].sub
    string    已订阅频道的数量。
  sessions.[N].psub
    string    已订阅模式的数量。
  sessions.[N].multi
    string    在事务中被执行的命令数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
