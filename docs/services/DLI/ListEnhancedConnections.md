# ListEnhancedConnections

该API用于查询该用户已创建的增强型跨源连接列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/datasource/enhanced-connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询最大连接个数，默认100。
  --name
    optional    string    query    连接名。
  --offset
    optional    integer    query    查询结果偏移量，默认为0（连接以创建时间进行排序）
  --status
    optional    string    query    连接状态，包括以下两种状态：
    ACTIVE：已激活
    DELETED：已删除
  --tags
    optional    string    query    标签
```

## 请求示例

1. 执行 `hcloud DLI ListEnhancedConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListEnhancedConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DLI ListEnhancedConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections
    array    跨源连接信息列表。
  connections.available_queue_info
    array    各个队列创建对等连接的信息。
  connections.available_queue_info.err_msg
    string    状态为失败时的详细报错信息。
  connections.available_queue_info.name
    string    队列名称。
  connections.available_queue_info.peer_id
    string    对等连接ID。
  connections.available_queue_info.status
    string    连接状态。CREATING：跨源连接正在创建中；ACTIVE：跨源连接创建成功，与目的地址连接正常；FAILED：跨源连接创建失败。
  connections.available_queue_info.update_time
    integer    更新时间。
  connections.create_time
    integer    创建连接的时间。为UTC的时间戳。
  connections.dest_network_id
    string    对应服务的子网网络标识。
  connections.dest_vpc_id
    string    对应服务的虚拟私有云标识。
  connections.elastic_resource_pools
    array    各个弹性资源池创建对等连接的信息。
  connections.elastic_resource_pools.err_msg
    string    状态为失败时的详细报错信息。
  connections.elastic_resource_pools.name
    string    队列名称。
  connections.elastic_resource_pools.peer_id
    string    对等连接ID。
  connections.elastic_resource_pools.status
    string    连接状态。CREATING：跨源连接正在创建中；ACTIVE：跨源连接创建成功，与目的地址连接正常；FAILED：跨源连接创建失败。
  connections.elastic_resource_pools.update_time
    integer    更新时间。
  connections.hosts
    array    用户自定义主机信息
  connections.hosts.ip
    string    主机对应的IPv4地址。
  connections.hosts.name
    string    自定义主机名称。长度128，数字字母下划线("_")横杠("-")句点(".")组成，字母开头。
  connections.id
    string    连接ID，用于标识跨源连接的UUID。
  connections.ipv6_enable
    boolean    是否启用IPv6。
  connections.isPrivis
    boolean    该增强跨源连接如果做过项目赋权，则该字段是"false"，否则为"true"。
  connections.name
    string    创建连接时，用户自定义的连接名称。
  connections.status
    string    连接状态，包括以下两种状态：
    ACTIVE：已激活
    DELETED：已删除
  count
    integer    返回的跨源连接个数。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "available_queue_info": [
        {
          "err_msg": "msg",
          "name": "resource_mode_1",
          "peer_id": "d2ae6628-fa37-4e04-806d-c59c497492d1",
          "status": "ACTIVE",
          "update_time": 1566889577861
        }
      ],
      "create_time": 1566888011125,
      "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
      "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
      "elastic_resource_pools": [
        {
          "err_msg": "msg",
          "name": "resource_mode_1",
          "peer_id": "d2ae6628-fa37-4e04-806d-c59c497492d1",
          "status": "ACTIVE",
          "update_time": 1566889577861
        }
      ],
      "hosts": [
        {
          "ip": "192.168.0.2",
          "name": "ecs-97f8-0001"
        }
      ],
      "id": "4c693ecc-bab8-4113-a838-129cedc9a563",
      "ipv6_enable": true,
      "isPrivis": true,
      "name": "withvpc",
      "status": "ACTIVE"
    }
  ],
  "count": 1,
  "is_success": true,
  "message": "message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
