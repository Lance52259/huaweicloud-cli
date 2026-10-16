# ListConnectionMonitors

查询VPN连接监控列表

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/connection-monitors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id.[N]
    optional    array<string>    query    企业项目id
  --vpn_connection_id
    optional    string    query    VPN连接Id
```

## 请求示例

1. 执行 `hcloud VPN ListConnectionMonitors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN ListConnectionMonitors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "vpn_connection_id": "value"
  }
}
```

```bash
hcloud VPN ListConnectionMonitors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connection_monitors
    array    VPN连接监控列表
  connection_monitors.destination_ip
    string    VPN连接监控的目的地址
  connection_monitors.id
    string    VPN连接监控ID
  connection_monitors.proto_type
    string    预留字段，nqa使用的协议类型，目前使用默认值ICMP
  connection_monitors.source_ip
    string    VPN连接监控的源地址
  connection_monitors.status
    string    VPN连接监控状态
  connection_monitors.type
    string    监控类型，取值范围：gateway
  connection_monitors.vpn_connection_id
    string    VPN连接监控对应的VPN连接ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection_monitors": [
    {
      "destination_ip": "string",
      "id": "string",
      "proto_type": "string",
      "source_ip": "string",
      "status": "string",
      "type": "string",
      "vpn_connection_id": "string"
    }
  ],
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
