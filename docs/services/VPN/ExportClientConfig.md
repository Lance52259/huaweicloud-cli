# ExportClientConfig

导出客户端配置信息

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/client-config/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_server_id
    required    string    path    VPN服务端 ID
  --os_type
    optional    string    body    操作系统类型
```

## 请求示例

```bash
hcloud VPN ExportClientConfig --cli-profile=profileName --project_id=value --vpn_server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  client_config
    string    客户端配置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "client_config": "client dev tun proto tcp remote xx.xx.xx.xx 1194 resolv-retry infinite nobind remote-cert-tls server data-ciphers AES-128-GCM --cert {user.crt} --key {user.key} verb 3 \u003cca\u003e -----BEGIN CERTIFICATE----- XXXXXXXXXXXXXXXXXXXXXX -----END CERTIFICATE----- \u003c/ca\u003e\nreneg-sec 0 "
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
