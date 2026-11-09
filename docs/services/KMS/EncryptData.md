# EncryptData

- 功能介绍：加密数据，用指定的用户主密钥加密数据。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/encrypt-data`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --plain_text
    required    string    body    明文数据，1~4096字节，满足正则匹配“^.{1,4096}$”，且转化为byte数组后长度取值范围为1~4096字节。
  --additional_authenticated_data
    optional    string    body    身份验证的非敏感额外数据。任意字符串，长度不超过128字节。
  --encryption_algorithm
    optional    string    body    数据加密算法，仅使用非对称密钥需要指定该参数，默认值为“SYMMETRIC_DEFAULT”，合法枚举值如下：
     - SYMMETRIC_DEFAULT
     - RSAES_OAEP_SHA_256
     - SM2_ENCRYPT
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KMS EncryptData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS EncryptData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "additional_authenticated_data": "string",
    "encryption_algorithm": "SYMMETRIC_DEFAULT",
    "key_id": "string",
    "plain_text": "string",
    "sequence": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS EncryptData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID。
  cipher_text
    string    DEK密文16进制，两位表示1byte。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cipher_text": "AgDoAG7EsEc2OHpQxz4gDFDH54CqwaelpTdEl+RFXXX...",
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
