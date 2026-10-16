# UpdateVgwCertificate

更新租户VPN网关所使用的证书，包括签名证书、签名私钥、加密证书、加密私钥和CA证书链。当前只支持国密证书

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/certificate/{{certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate_id
    required    string    path    VPN网关证书ID
  --vgw_id
    required    string    path    VPN网关实例ID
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

1. 执行 `hcloud VPN UpdateVgwCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN UpdateVgwCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certificate": {
      "certificate": "value",
      "certificate_chain": "value",
      "enc_certificate": "value",
      "enc_private_key": "value",
      "name": "value",
      "private_key": "value"
    }
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value",
    "vgw_id": "value"
  }
}
```

```bash
hcloud VPN UpdateVgwCertificate --cli-profile=profileName --cli-jsonInput=request.json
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
  certificate.signature_algorithm
    string    证书签名算法，国密证书时为签名证书签名算法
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
    "signature_algorithm": "string",
    "vgw_id": "string"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
