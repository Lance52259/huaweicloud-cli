# ValidateSignature

- 功能介绍：使用非对称密钥的私钥对消息或消息摘要进行签名验证。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/verify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --message
    required    string    body    待签名的消息摘要或者消息，消息长度要求小于4096字节，使用Base64编码。
  --signature
    required    string    body    待验证的签名值，使用Base64编码。
  --signing_algorithm
    required    string    body    签名算法，枚举如下：
     - RSASSA_PSS_SHA_256
     - RSASSA_PSS_SHA_384
     - RSASSA_PSS_SHA_512
     - RSASSA_PKCS1_V1_5_SHA_256
     - RSASSA_PKCS1_V1_5_SHA_384
     - RSASSA_PKCS1_V1_5_SHA_512
     - ECDSA_SHA_256
     - ECDSA_SHA_384
     - ECDSA_SHA_512
     - SM2DSA_SM3
     - ED25519_SHA_512
     - ED25519_PH_SHA_512
  --message_type
    optional    string    body    消息类型，默认为“DIGEST”，枚举如下：
     - DIGEST 表示消息摘要
     - RAW 表示消息原文
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff。
```

## 请求示例

1. 执行 `hcloud KMS ValidateSignature --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ValidateSignature --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "key_id": "value",
    "message": "value",
    "message_type": "value",
    "sequence": "value",
    "signature": "value",
    "signing_algorithm": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ValidateSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID。
  signature_valid
    string    签名验证合法性，“true”表示验证签名合法，“false”表示验证签名非法。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
  "signature_valid": "true"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
