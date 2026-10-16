# EncryptDatakey

- 功能介绍：加密数据密钥，用指定的主密钥加密数据密钥。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/encrypt-datakey`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datakey_plain_length
    required    string    body    DEK明文字节长度，取值范围为1~1024。
    DEK明文字节长度，取值为“64”。
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --plain_text
    required    string    body    CMK为AES时，DEK明文和DEK明文的SHA256（32字节）；CMK为SM4时，DEK明文和DEK明文的SM3（32字节），均为16进制字符串表示。
  --additional_authenticated_data
    optional    string    body    身份验证的非敏感额外数据。任意字符串，长度不超过128字节。
  --key_spec
    optional    string    body    指定待加密数据密钥的类型，仅四级密评场景生效。有效值： SM2、RSA。
  --pin
    optional    string    body    指定PIN码保护。仅四级密评场景支持该参数。
  --pin_type
    optional    string    body    pin码的类型，默认为“CipherText”，可选“PlainText”。仅四级密评场景支持该参数。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS EncryptDatakey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS EncryptDatakey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "datakey_plain_length": "value",
    "key_id": "value",
    "key_spec": "value",
    "pin": "value",
    "pin_type": "value",
    "plain_text": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS EncryptDatakey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID
  cipher_text
    string    DEK密文16进制，两位表示1byte。
  datakey_length
    string    DEK字节长度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cipher_text": "020098009EEAFCE122CAA5927D2XXX...",
  "datakey_length": "64",
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
