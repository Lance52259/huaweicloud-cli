# ImportClientCa

导入客户端 CA 证书

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/client-ca-certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --vpn_server_id
    required    string    path    VPN服务端 ID
  --client_ca_certificate.content
    required    string    body    内容
  --client_ca_certificate.name
    optional    string    body    证书名
```

## 请求示例

1. 执行 `hcloud VPN ImportClientCa --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN ImportClientCa --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_ca_certificate": {
      "content": "value",
      "name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "vpn_server_id": "value"
  }
}
```

```bash
hcloud VPN ImportClientCa --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  client_ca_certificate
    object    客户端CA证书
  client_ca_certificate.id
    string    ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "client_ca_certificate": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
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
