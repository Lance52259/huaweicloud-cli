# CreateParametersForImport

- 功能介绍：获取导入密钥的必要参数，包括密钥导入令牌和密钥加密公钥。
- 说明：返回的公钥类型默认为RSA_2048。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/get-parameters-for-import`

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
  --wrapping_algorithm
    required    string    body    密钥材料加密算法，枚举如下：
     - RSAES_OAEP_SHA_256
     - SM2_ENCRYPT，部分局点不支持该导入类型
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

```bash
hcloud KMS CreateParametersForImport --cli-profile=profileName --project_id=value --key_id=value --wrapping_algorithm=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID。
  import_token
    string    密钥导入令牌。
  expiration_time
    integer    导入参数到期时间，时间戳，即从1970年1月1日至该时间的总秒数。
  public_key
    string    加密密钥材料的公钥，base64格式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expiration_time": 1501578672,
  "import_token": "AACIBjY2ZTQxYjBmLTY3ZWItNDU4Ny04OTIxLWVhZXXX...",
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "public_key": "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCXXX..."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
