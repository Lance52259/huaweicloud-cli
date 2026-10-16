# ListP2cVgwConnections

List p2c vpn gateway connections

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --p2c_vgw_id
    required    string    path    P2C VPN网关实例ID
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --offset
    optional    integer    query    分页查询的偏移量
```

## 请求示例

```bash
hcloud VPN ListP2cVgwConnections --cli-profile=profileName --project_id=value --p2c_vgw_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections
    array    连接信息
  connections.client_ip
    string    客户端IP
  connections.client_user_name
    string    客户端用户名称
  connections.client_virtual_ip
    string    客户端虚拟IP
  connections.connection_established_time
    string    连接建立时间
  connections.connection_id
    string    连接ID
  connections.inbound_bytes
    integer    入网字节数
  connections.inbound_packets
    integer    入网包数
  connections.outbound_bytes
    integer    出网字节数
  connections.outbound_packets
    integer    出网包数
  connections.timestamp
    string    时间戳
  request_id
    string    请求ID
  total_count
    integer    总计数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "client_ip": "string",
      "client_user_name": "string",
      "client_virtual_ip": "string",
      "connection_established_time": "string",
      "connection_id": "string",
      "inbound_bytes": 0,
      "inbound_packets": 0,
      "outbound_bytes": 0,
      "outbound_packets": 0,
      "timestamp": "string"
    }
  ],
  "request_id": "string",
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
