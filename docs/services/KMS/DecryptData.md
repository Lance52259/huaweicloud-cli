# DecryptData

- 功能介绍：解密数据。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/decrypt-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cipher_text
    required    string    body    被加密数据密文。取值为加密数据结果中的cipher_text的值，满足正则匹配“^[0-9a-zA-Z+/=]{128,5648}$”。
  --additional_authenticated_data
    optional    string    body    身份验证的非敏感额外数据。任意字符串，长度不超过128字节。
  --encryption_algorithm
    optional    string    body    数据加密算法，仅使用非对称密钥需要指定该参数，默认值为“SYMMETRIC_DEFAULT”，合法枚举值如下：
     - SYMMETRIC_DEFAULT
     - RSAES_OAEP_SHA_256
     - SM2_ENCRYPT
  --key_id
    optional    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$”。仅当密文使用非对称密钥加密时才需要此参数。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS DecryptData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS DecryptData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "cipher_text": "value",
    "encryption_algorithm": "value",
    "key_id": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DecryptData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID。
  plain_text
    string    明文。
  plain_text_base64
    string    明文的Base64值，在非对称加密场景下，若加密的明文中含有不可见字符，则解密结果以该值为准。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "plain_text": "hello world",
  "plain_text_base64": "aGVsbG8gd29ybGQ="
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
