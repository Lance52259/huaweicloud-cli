# ListInstanceSessions

获取实例的会话。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --node_id
    optional    string    query    节点ID。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListInstanceSessions --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_sessions.[N].node_id
    string    节点ID。
  node_sessions.[N].total_count
    integer    总会话数。
  node_sessions.[N].sessions.[N].id
    string    会话ID。
  node_sessions.[N].sessions.[N].name
    string    连接名。
  node_sessions.[N].sessions.[N].cmd
    string    最近一次执行的命令。
  node_sessions.[N].sessions.[N].age
    string    以秒计算的已连接时长。
  node_sessions.[N].sessions.[N].idle
    string    以秒计算的空闲时长。
  node_sessions.[N].sessions.[N].db
    string    该客户端正在使用的数据库ID。
  node_sessions.[N].sessions.[N].addr
    string    客户端的地址和端口。
  node_sessions.[N].sessions.[N].fd
    string    套接字所使用的文件描述符。
  node_sessions.[N].sessions.[N].sub
    string    已订阅频道的数量。
  node_sessions.[N].sessions.[N].psub
    string    已订阅模式的数量。
  node_sessions.[N].sessions.[N].multi
    string    在事务中被执行的命令数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_sessions": [
    {
      "node_id": "8436a91546294036b75931e879882200in06",
      "sessions": [
        {
          "addr": "127.0.0.1:8080",
          "age": 8888581,
          "cmd": "get",
          "db": 0,
          "fd": 1311,
          "id": 54487,
          "idle": 8888581,
          "multi": -1,
          "name": "cli",
          "psub": 0,
          "sub": 0
        }
      ],
      "total_count": 1
    },
    {
      "node_id": "8123sa46294daw13def423fw79882200in06",
      "sessions": [
        {
          "addr": "127.0.0.1:8080",
          "age": 3124124,
          "cmd": "get",
          "db": 0,
          "fd": 1312,
          "id": 54488,
          "idle": 4414141,
          "multi": -1,
          "name": "cli",
          "psub": 0,
          "sub": 0
        }
      ],
      "total_count": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
