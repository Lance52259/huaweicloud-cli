# DecryptDatakeyCapsule

解密密钥胶囊

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/datakey-capsule/decrypt`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datakey_capsule
    required    string    body    **参数解释：**
    密钥胶囊
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --key_id
    required    string    body    **参数解释：**
    密钥ID
    **约束限制：**
    UUID格式，满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attestation_document.custom_public_key
    optional    string    body    **参数解释：**
    通用类型接入点公钥信息
    **约束限制：**
    格式是X509公钥格式中的Base64字符串
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attestation_document.custom_signature
    optional    string    body    **参数解释：**
    通用类型接入点的签名信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attestation_document.ecs_signature
    optional    string    body    **参数解释：**
    ECS证明文档
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attestation_document.expire_time
    optional    string    body    **参数解释：**
    通用类型签名信息过期时间
    **约束限制：**
    时间格式是ISO 8601格式，yyyy-mm-ddTHH:MM:SSZ
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attestation_document.service_token
    optional    string    body    **参数解释：**
    CCE类型访问凭证
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --public_key
    optional    string    body    **参数解释：**
    公钥信息，使用RSAES_OAEP_SHA_256算法加密；如果传递了public_key，KMS会使用该公钥对明文数据密钥进行加密，并返回加密后的数据密钥
    **约束限制：**
    仅支持RSA公钥
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud KMS DecryptDatakeyCapsule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS DecryptDatakeyCapsule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attestation_document": {
      "custom_public_key": "value",
      "custom_signature": "value",
      "ecs_signature": "value",
      "expire_time": "value",
      "service_token": "value"
    },
    "datakey_capsule": "value",
    "key_id": "value",
    "public_key": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DecryptDatakeyCapsule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    **参数解释：**
    密钥ID
    **取值范围：**
    不涉及
  instance_id
    string    **参数解释：**
    解密胶囊所在的实例ID
    **取值范围：**
    ECS ID，CCE的集群ID或者通用场景的access_point_id
  datakey
    string    **参数解释：**
    datakey和datakey_cipher响应二选一，如果请求参数中没传递public_key，则返回datakey
    **取值范围：**
    不涉及
  datakey_cipher
    string    **参数解释：**
    datakey和datakey_cipher响应二选一，如果请求参数中传递了public_key，使用public_key加密datakey后返回datakey_cipher
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datakey": "string",
  "datakey_cipher": "string",
  "instance_id": "string",
  "key_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
