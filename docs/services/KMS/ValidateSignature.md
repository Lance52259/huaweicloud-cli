# ValidateSignature

- 功能介绍：使用非对称密钥的私钥对消息或消息摘要进行签名验证。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/verify`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud KMS ValidateSignature --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ValidateSignature --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "key_id": "string",
    "message": "string",
    "message_type": "DIGEST",
    "sequence": "string",
    "signature": "string",
    "signing_algorithm": "RSASSA_PSS_SHA_256"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS ValidateSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
