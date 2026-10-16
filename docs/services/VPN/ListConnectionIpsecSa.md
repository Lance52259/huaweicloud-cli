# ListConnectionIpsecSa

根据连接ID，查询指定的VPN连接网段协商信息

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-connection/{{vpn_connection_id}}/ipsec-sa`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_connection_id
    required    string    path    vpn连接ID
```

## 请求示例

```bash
hcloud VPN ListConnectionIpsecSa --cli-profile=profileName --project_id=value --vpn_connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  sa_infos
    array    -
  sa_infos.collected_at
    string    数据收集时间
  sa_infos.dest_ip_cidr
    string    目的IP网段
  sa_infos.id
    string    网段协商ID
  sa_infos.packets_recv
    number    接收包
  sa_infos.packets_sent
    number    发送包
  sa_infos.source_ip_cidr
    string    源IP网段
  sa_infos.traffic_recv
    number    接收流量(Byte)
  sa_infos.traffic_sent
    number    发送流量(Byte)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "sa_infos": [
    {
      "collected_at": "string",
      "dest_ip_cidr": "string",
      "id": "string",
      "packets_recv": 0,
      "packets_sent": 0,
      "source_ip_cidr": "string",
      "traffic_recv": 0,
      "traffic_sent": 0
    }
  ]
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
