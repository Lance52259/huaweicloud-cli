# ShowConnectionStatistics

查询客户端IP访问至DDS数据库实例的连接数统计信息。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/conn-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --node_id
    optional    string    query    节点ID。
    - 如取空值，则默认查询实例下所有允许连接的节点的连接数信息。
```

## 请求示例

```bash
hcloud DDS ShowConnectionStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_connections
    integer    总连接数，包括内部连接与外部连接。
  total_inner_connections
    integer    内部总连接数。
  total_outer_connections
    integer    外部总连接数。
  inner_connections.[N].client_ip
    string    连接到该实例或节点的客户端IP地址。
  inner_connections.[N].count
    integer    该IP对应的连接数。
  outer_connections.[N].client_ip
    string    连接到该实例或节点的客户端IP地址。
  outer_connections.[N].count
    integer    该IP对应的连接数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "inner_connections": [
    {
      "client_ip": "10.10.10.24",
      "count": 9
    },
    {
      "client_ip": "9.3.185.42",
      "count": 6
    },
    {
      "client_ip": "10.10.4.156",
      "count": 3
    }
  ],
  "outer_connections": [
    {
      "client_ip": "10.10.10.25",
      "count": 11
    },
    {
      "client_ip": "9.3.185.46",
      "count": 8
    },
    {
      "client_ip": "10.10.4.157",
      "count": 4
    }
  ],
  "total_connections": 75,
  "total_inner_connections": 50,
  "total_outer_connections": 25
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
