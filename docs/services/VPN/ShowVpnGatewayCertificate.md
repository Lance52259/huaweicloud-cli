# ShowVpnGatewayCertificate

根据VPN网关ID，查询所指定的VPN网关证书

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vgw_id
    required    string    path    VPN网关实例ID
```

## 请求示例

```bash
hcloud VPN ShowVpnGatewayCertificate --cli-profile=profileName --project_id=value --vgw_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate
    string    证书
  certificate.certificate_chain_expire_time
    string    CA证书过期时间
  certificate.certificate_chain_serial_number
    string    CA证书序列号
  certificate.certificate_chain_subject
    string    CA证书主题
  certificate.certificate_expire_time
    string    证书过期时间，国密证书时为签名证书过期时间
  certificate.certificate_serial_number
    string    证书序列号，国密证书时为签名证书序列号
  certificate.certificate_subject
    string    证书主题，国密证书时为签名证书主题
  certificate.created_at
    string    创建时间
  certificate.enc_certificate_expire_time
    string    国密证书的加密证书过期时间
  certificate.enc_certificate_serial_number
    string    国密证书的加密证书序列号，
  certificate.enc_certificate_subject
    string    国密证书的加密证书主题
  certificate.id
    string    VPN网关证书ID
  certificate.issuer
    string    证书颁发者，国密证书时为签名证书颁发者
  certificate.name
    string    VPN网关证书名称
  certificate.project_id
    string    租户的项目ID
  certificate.signature_algorithm
    string    证书签名算法，国密证书时为签名证书签名算法
  certificate.status
    string    网关证书状态
  certificate.updated_at
    string    更新时间
  certificate.vgw_id
    string    VPN网关ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate": {
    "certificate_chain_expire_time": "string",
    "certificate_chain_serial_number": "string",
    "certificate_chain_subject": "string",
    "certificate_expire_time": "string",
    "certificate_serial_number": "string",
    "certificate_subject": "string",
    "created_at": "string",
    "enc_certificate_expire_time": "string",
    "enc_certificate_serial_number": "string",
    "enc_certificate_subject": "string",
    "id": "string",
    "issuer": "string",
    "name": "string",
    "project_id": "string",
    "signature_algorithm": "string",
    "status": "BOUND",
    "updated_at": "string",
    "vgw_id": "string"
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
