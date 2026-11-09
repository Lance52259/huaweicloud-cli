# UpdateVpnServer

更新指定VPN 服务端

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_server_id
    required    string    path    VPN服务端 ID
  --vpn_server
    required    string    body    服务端请求对象
  --vpn_server.client_auth_type
    optional    string    body    客户端认证类型
  --vpn_server.client_cidr
    optional    string    body    客户端网段
  --vpn_server.dns_servers.[N]
    optional    array<string>    body    DNS服务器列表，最多两个DNS
  --vpn_server.idp_name
    optional    string    body    身份提供商名称。
  --vpn_server.local_subnets.[N]
    optional    array<string>    body    本端网段列表,至少有一个本端网段
  --vpn_server.server_certificate.id
    optional    string    body    服务端证书ID,为CCM服务中的证书ID
  --vpn_server.ssl_options.encryption_algorithm
    optional    string    body    加密算法
  --vpn_server.ssl_options.port
    optional    integer    body    端口
  --vpn_server.ssl_options.protocol
    optional    string    body    协议
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN UpdateVpnServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN UpdateVpnServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vpn_server": {
      "client_auth_type": "CERT",
      "client_cidr": "172.16.0.1/24",
      "dns_servers": [
        {}
      ],
      "idp_name": "string",
      "local_subnets": [
        {}
      ],
      "server_certificate": {
        "id": "scsxxx9545502xxx"
      },
      "ssl_options": {
        "encryption_algorithm": "AES-128-GCM",
        "port": 443,
        "protocol": "TCP"
      }
    }
  },
  "path": {
    "project_id": "value",
    "vpn_server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN UpdateVpnServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
