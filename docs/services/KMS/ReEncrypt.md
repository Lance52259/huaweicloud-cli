# ReEncrypt

将密文使用源密钥解密后，再使用指定的新密钥加密。
能将CreateDatekey，CreateDatakeyWithoutPlainText,EncryptDatakey加密的数据密钥密文重新加密成新的数据密钥密文。
能将EncryptData加密的密文重新加密成新的密文。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/re-encrypt`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cipher_text
    required    string    body    需要进行重加密的密文。
  --destination_key_id
    required    string    body    目的密钥ID,用于加密解密后的明文
  --datakey_cipher_length
    optional    string    body    当密文是CBC 模式加密的 数据密钥时，需要指定datakey_cipher_length。表示明文密钥材料的字节数
  --destination_additional_authenticated_data
    optional    string    body    如果指定了值，会在重加密时，作为aad参与计算
  --destination_encryption_algorithm
    optional    string    body    重加密新密文时使用的加密算法。默认值为“SYMMETRIC_DEFAULT”，合法枚举值如下：
    SYMMETRIC_DEFAULT
    RSAES_OAEP_SHA_1
    RSAES_OAEP_SHA_256
    SM2_ENCRYPT
    注意：RSAES_OAEP_SHA_1已不再安全，请谨慎使用
  --source_additional_authenticated_data
    optional    string    body    加密原密文时使用的aad信息。如果加密时，没指定aad，则不能填写，否则会造成解密失败
  --source_encryption_algorithm
    optional    string    body    加密原密文时使用的加密算法。默认值为“SYMMETRIC_DEFAULT”，合法枚举值如下：
    SYMMETRIC_DEFAULT
    RSAES_OAEP_SHA_1
    RSAES_OAEP_SHA_256
    SM2_ENCRYPT
    注意：RSAES_OAEP_SHA_1已不再安全，请谨慎使用
  --source_key_id
    optional    string    body    原密钥ID，用于解密密文。对于非对称密钥加密的密文source_key_id必填。对于对称密钥加密的密文，推荐填写source_key_id。kms会优先使用您填写的source_key_id进行解密。不填时会尝试从密文中解析出加密时使用的密钥ID进行解密。
```

## 请求示例

1. 执行 `hcloud KMS ReEncrypt --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ReEncrypt --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cipher_text": "value",
    "datakey_cipher_length": "value",
    "destination_additional_authenticated_data": "value",
    "destination_encryption_algorithm": "value",
    "destination_key_id": "value",
    "source_additional_authenticated_data": "value",
    "source_encryption_algorithm": "value",
    "source_key_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ReEncrypt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    重新加密时使用的密钥ID
  source_key_id
    string    加密原密文时使用的密钥ID
  source_encryption_algorithm
    string    原密文加密时使用的加密算法
  destination_encryption_algorithm
    string    重新加密时使用的加密算法
  cipher_text
    string    重新加密后的密文
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cipher_text": "string",
  "destination_encryption_algorithm": "string",
  "key_id": "string",
  "source_encryption_algorithm": "string",
  "source_key_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
