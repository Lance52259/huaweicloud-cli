# DeriveSharedSecret

功能介绍：派生共享密钥

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/derive-shared-secret`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_agreement_algorithm
    required    string    body    密钥协商算法，仅支持ECDH
  --key_id
    required    string    body    密钥ID
  --public_key
    required    string    body    对端密钥对的的公钥，您需要保证是EC_P256，EC_384，SECP256K1或SM2(仅中国区域支持)密钥对的公钥。公钥的格式必须是DER-encoded X.509类型的Base64的字符串
  --recipient.attestation_document
    optional    string    body    擎天机密计算证明文档
  --recipient.key_encryption_algorithm
    optional    string    body    指定加密算法，仅支持RSAES_OAEP_SHA_256
```

## 请求示例

1. 执行 `hcloud KMS DeriveSharedSecret --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS DeriveSharedSecret --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "key_agreement_algorithm": "value",
    "key_id": "value",
    "public_key": "value",
    "recipient": {
      "attestation_document": "value",
      "key_encryption_algorithm": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DeriveSharedSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID
  key_agreement_algorithm
    string    密钥协商算法
  shared_secret
    string    由KMS私钥和您的对端公钥协商出的密钥，Base64格式，如果响应体包含了ciphertext_recipient，则不会包含shared_secret
  ciphertext_recipient
    string    KMS私钥和您的对端公钥协商出的密钥经过擎天证明文档加密后的密文，密文仅能被机密环境中的私钥解密，指定擎天证明文档后，才会响应ciphertext_recipient，否则通过shared_secret响应明文的共享密钥
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_agreement_algorithm": "ECDH",
  "key_id": "f1b8b45f-9f87-43e2-b00c-8a4ca6eb1e39",
  "shared_secret": "9ZV21q1r/zKBEibefcb0BgssKTwK0wTTstze45vZ358="
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
