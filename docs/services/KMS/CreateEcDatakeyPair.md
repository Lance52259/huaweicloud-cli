# CreateEcDatakeyPair

- 功能介绍：创建EC数据密钥对，返回结果包含明文公钥和密文私钥，根据参数决定是否返回明文私钥。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/create-ec-datakey-pair`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --key_spec
    required    string    body    需要包含算法、长度、曲线信息。可选值有ECC_NIST_P256 | ECC_NIST_P384 | ECC_NIST_P521 | ECC_SECG_P256K1 | SM2
  --additional_authenticated_data
    optional    string    body    认证加密的额外信息，请不要填写敏感信息
  --pin
    optional    string    body    指定PIN码保护。仅四级密评场景支持该参数。
  --pin_type
    optional    string    body    pin码的类型，默认为“CipherText”，可选“PlainText”。仅四级密评场景支持该参数。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
  --with_plain_text
    optional    boolean    body    是否返回明文私钥，默认为true
```

## 请求示例

1. 执行 `hcloud KMS CreateEcDatakeyPair --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateEcDatakeyPair --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "key_id": "value",
    "key_spec": "value",
    "pin": "value",
    "pin_type": "value",
    "sequence": "value",
    "with_plain_text": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateEcDatakeyPair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID。
  key_spec
    string    需要包含算法、长度、曲线信息。可选值有RSA_2048 | RSA_3072 | RSA_4096 | ECC_NIST_P256 | ECC_NIST_P384 | ECC_NIST_P521 | ECC_SECG_P256K1 | SM2
  public_key
    string    明文公钥信息
  private_key_cipher_text
    string    密文私钥
  private_key_plain_text
    string    明文私钥。private_key_plain_text、wrapped_private_key和ciphertext_recipient只能有一个有值
  wrapped_private_key
    string    由自定义私钥加密的密文私钥。private_key_plain_text、wrapped_private_key和ciphertext_recipient只能有一个有值
  ciphertext_recipient
    string    由擎天公钥信息加密的密文私钥。private_key_plain_text、wrapped_private_key和ciphertext_recipient只能有一个有值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ciphertext_recipient": "ciphertext_recipient",
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
  "key_spec": "ECC_NIST_P256",
  "private_key_cipher_text": "private_key_cipher_text",
  "private_key_plain_text": "private_key_plain_text",
  "public_key": "public_key",
  "wrapped_private_key": "wrapped_private_key"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
