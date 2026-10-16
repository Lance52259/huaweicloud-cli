# ShowEnhancedConnection

该API用于查询该用户指定的已创建的增强型跨源连接。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/datasource/enhanced-connections/{{connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID，用于标识跨源连接的UUID。
```

## 请求示例

```bash
hcloud DLI ShowEnhancedConnection --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  available_queue_info
    array    各个队列创建对等连接的信息。
  available_queue_info.err_msg
    string    状态为失败时的详细报错信息。
  available_queue_info.name
    string    队列名称。
  available_queue_info.peer_id
    string    对等连接ID。
  available_queue_info.status
    string    连接状态。CREATING：跨源连接正在创建中；ACTIVE：跨源连接创建成功，与目的地址连接正常；FAILED：跨源连接创建失败。
  available_queue_info.update_time
    integer    更新时间。
  create_time
    integer    创建连接的时间。为UTC的时间戳。
  dest_network_id
    string    对应服务的子网网络标识。
  dest_vpc_id
    string    对应服务的虚拟私有云标识。
  elastic_resource_pools
    array    各个弹性资源池创建对等连接的信息。
  elastic_resource_pools.err_msg
    string    状态为失败时的详细报错信息。
  elastic_resource_pools.name
    string    队列名称。
  elastic_resource_pools.peer_id
    string    对等连接ID。
  elastic_resource_pools.status
    string    连接状态。CREATING：跨源连接正在创建中；ACTIVE：跨源连接创建成功，与目的地址连接正常；FAILED：跨源连接创建失败。
  elastic_resource_pools.update_time
    integer    更新时间。
  hosts
    array    用户自定义主机信息。
  hosts.ip
    string    主机对应的IPv4地址。
  hosts.name
    string    自定义主机名称。长度128，数字字母下划线("_")横杠("-")句点(".")组成，字母开头。
  id
    string    连接ID，用于标识跨源连接的UUID。
  ipv6_enable
    boolean    是否启用IPv6
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息为空。
  name
    string    创建连接时，用户自定义的连接名称。
  status
    string    连接状态，包括以下两种状态：
    ACTIVE：已激活
    DELETED：已删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
  "is_success": true,
  "message": "message",
  "name": "withvpc",
  "status": "ACTIVE"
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
