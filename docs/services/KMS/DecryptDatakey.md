# DecryptDatakey

- 功能介绍：解密数据密钥，用指定的主密钥解密数据密钥。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/decrypt-datakey`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cipher_text
    required    string    body    DEK密文及元数据的16进制字符串。取值为加密数据密钥结果中的cipher_text的值。
  --datakey_cipher_length
    required    string    body    密钥字节长度，取值范围为1~1024。
    密钥字节长度，取值为“64”。
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --additional_authenticated_data
    optional    string    body    身份验证的非敏感额外数据。任意字符串，长度不超过128字节。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS DecryptDatakey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS DecryptDatakey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "cipher_text": "value",
    "datakey_cipher_length": "value",
    "key_id": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DecryptDatakey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_key
    string    DEK明文的16进制字符串。
  datakey_length
    string    DEK明文字节长度。
  datakey_dgst
    string    DEK明文的SHA256值对应的16进制字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_key": "000000e724d9cb35df84bb474a37fXXX...",
  "datakey_dgst": "F5A5FD42D16A20302798EF6ED3099XXX...",
  "datakey_length": "64"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
