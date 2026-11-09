# UpdateVgwCertificate

更新租户VPN网关所使用的证书，包括签名证书、签名私钥、加密证书、加密私钥和CA证书链。当前只支持国密证书

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/certificate/{{certificate_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate_id
    required    string    path    VPN网关证书ID
  --vgw_id
    required    string    path    VPN网关实例ID
  --certificate
    required    string    body    证书
  --certificate.certificate
    optional    string    body    证书内容，国密证书时为签名证书内容
  --certificate.certificate_chain
    optional    string    body    VPN网关CA证书内容
  --certificate.enc_certificate
    optional    string    body    国密证书的加密证书内容
  --certificate.enc_private_key
    optional    string    body    国密证书的加密证书私钥
  --certificate.name
    optional    string    body    VPN网关证书名称
  --certificate.private_key
    optional    string    body    证书私钥，国密证书时为签名证书私钥
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN UpdateVgwCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN UpdateVgwCertificate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "certificate": {
      "certificate": "string",
      "certificate_chain": "string",
      "enc_certificate": "string",
      "enc_private_key": "string",
      "name": "string",
      "private_key": "string"
    }
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value",
    "vgw_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN UpdateVgwCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate
    string    证书
  certificate.id
    string    VPN网关证书ID
  certificate.name
    string    VPN网关证书名称
  certificate.vgw_id
    string    VPN网关ID
  certificate.issuer
    string    证书颁发者，国密证书时为签名证书颁发者
  certificate.signature_algorithm
    string    证书签名算法，国密证书时为签名证书签名算法
  certificate.certificate_serial_number
    string    证书序列号，国密证书时为签名证书序列号
  certificate.certificate_subject
    string    证书主题，国密证书时为签名证书主题
  certificate.certificate_expire_time
    string    证书过期时间，国密证书时为签名证书过期时间
  certificate.certificate_chain_serial_number
    string    CA证书序列号
  certificate.certificate_chain_subject
    string    CA证书主题
  certificate.certificate_chain_expire_time
    string    CA证书过期时间
  certificate.enc_certificate_serial_number
    string    国密证书的加密证书序列号，
  certificate.enc_certificate_subject
    string    国密证书的加密证书主题
  certificate.enc_certificate_expire_time
    string    国密证书的加密证书过期时间
  certificate.created_at
    string    创建时间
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
    "signature_algorithm": "string",
    "vgw_id": "string"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
