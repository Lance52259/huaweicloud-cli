# DecryptDatakeyCapsule

解密密钥胶囊

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/datakey-capsule/decrypt`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud KMS DecryptDatakeyCapsule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS DecryptDatakeyCapsule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attestation_document": {
      "custom_public_key": "string",
      "custom_signature": "string",
      "ecs_signature": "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",
      "expire_time": "string",
      "service_token": "string"
    },
    "datakey_capsule": "0101240039616632303030372d323433352d343738302d613265652d65333831623732643662623802800085b4616c6c6f7765645f6163636573735f706f696e74c0ba616c6c6f7765645f646174615f73656375726974795f7a6f6e65c0a8706f6c6963794964d92466353265303566372d353839612d346261302d393539372d653738666462323161393435af76616c69646974795f706572696f64c0a776657273696f6ea476312e30038c0005004800498d83d9aea3d35fe29ca26961b94777b6826b779ba94b226a09350eef143a2131376330356539392d613463382d346335382d613238632d33356664363536626636366200000000201f1e1d1c1b1a191817161514131211100f0e0d0c0b0a0908070605040302017508fb71b660b6754a2b2643e1e3ea907a6826d960cbe6c43a0e8da59e49c1c10448003046022100940a1678a6e622110b9bc83035820b55d6d261a4d6af7ca6d2d43a1af4362ea0022100bed1d9017e12f31a4a566ae3bd1615cb8da02f8ecfadc3369619d1000c7d1347",
    "key_id": "17c05e99-a4c8-4c58-a28c-35fd656bf66b",
    "public_key": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS DecryptDatakeyCapsule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
