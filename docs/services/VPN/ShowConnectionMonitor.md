# ShowConnectionMonitor

根据VPN连接监控的ID,查询指定的VPN连接监控

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/connection-monitors/{{connection_monitor_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_monitor_id
    required    string    path    VPN连接监控的ID
```

## 请求示例

```bash
hcloud VPN ShowConnectionMonitor --cli-profile=profileName --project_id=value --connection_monitor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connection_monitor
    string    VPN连接监控
  connection_monitor.destination_ip
    string    VPN连接监控的目的地址
  connection_monitor.id
    string    VPN连接监控ID
  connection_monitor.proto_type
    string    预留字段，nqa使用的协议类型，目前使用默认值ICMP
  connection_monitor.source_ip
    string    VPN连接监控的源地址
  connection_monitor.status
    string    VPN连接监控状态
  connection_monitor.type
    string    监控类型，取值范围：gateway
  connection_monitor.vpn_connection_id
    string    VPN连接监控对应的VPN连接ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection_monitor": {
    "destination_ip": "string",
    "id": "string",
    "proto_type": "string",
    "source_ip": "string",
    "status": "string",
    "type": "string",
    "vpn_connection_id": "string"
  },
  "request_id": "string"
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
