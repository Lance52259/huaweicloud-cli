# CreateDatakey

- 功能介绍：创建数据密钥，返回结果包含明文和密文。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/create-datakey`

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
  --additional_authenticated_data
    optional    string    body    身份验证的非敏感额外数据。任意字符串，长度不超过128字节。
  --datakey_length
    optional    string    body    密钥bit位长度。取值为8的倍数，取值范围为8~8192。
    说明：
     datakey_length和key_spec二选一。
      - 若datakey_length和key_spec都为空，默认生成256bit的密钥。
      - 若datakey_length和key_spec都指定了值，仅datakey_length生效。
  --key_spec
    optional    string    body    指定生成的密钥bit位长度。有效值：AES_256、AES_128、SM4、HMAC_256、HMAC_384、HMAC_512、HMAC_SM3。
     - AES_256：表示256比特的对称密钥。
     - AES_128：表示128比特的对称密钥。
     - SM4：表示SM4密钥。
     - HMAC_256：表示HMAC_256密钥。
     - HMAC_384：表示HMAC_384密钥。
     - HMAC_512：表示HMAC_512密钥。
     - HMAC_SM3：表示HMAC_SM3密钥。   
     说明：
     datakey_length和key_spec二选一。
      - 若datakey_length和key_spec都为空，默认生成256bit的密钥。
      - 若datakey_length和key_spec都指定了值，仅datakey_length生效。
  --pin
    optional    string    body    pin码，用于数据密钥的认证，仅四级密评场景生效
  --pin_type
    optional    string    body    pin码的类型，默认为“CipherText”：
    - PlainText：表示明文pin
    - CipherText：表示密文pin
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS CreateDatakey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateDatakey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "datakey_length": "value",
    "key_id": "value",
    "key_spec": "value",
    "pin": "value",
    "pin_type": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateDatakey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID。
  plain_text
    string    DEK明文16进制，两位表示1byte。
  cipher_text
    string    DEK密文16进制，两位表示1byte。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cipher_text": "020098009EEAFCE122CAA5927D2XXX...",
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
  "plain_text": "8151014275E426C72EE7D44267XXXXX..."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
