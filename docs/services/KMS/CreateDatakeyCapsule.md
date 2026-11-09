# CreateDatakeyCapsule

创建密钥胶囊

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/datakey-capsule/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datakey_length
    required    string    body    **参数解释：**
    待创建的数据密钥长度
    **约束限制：**
    256或者128二选一
    **取值范围：**
    - 128
    - 256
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
  --key_policy
    optional    string    body    **参数解释：**
    密钥策略ID和内联的密钥策略二选一
    **约束限制：**
    仅支持RSA公钥
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --policy_id
    optional    string    body    **参数解释：**
    密钥策略ID和内联的密钥策略二选一
    **约束限制：**
    仅支持RSA公钥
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

执行 `hcloud KMS CreateDatakeyCapsule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateDatakeyCapsule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "datakey_length": "AES_256",
    "key_id": "17c05e99-a4c8-4c58-a28c-35fd656bf66b",
    "key_policy": "string",
    "policy_id": "f52e05f7-589a-4ba0-9597-e78fdb21a945",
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
hcloud KMS CreateDatakeyCapsule --cli-profile=profileName --cli-jsonInput=request.json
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
  datakey_capsule
    string    **参数解释：**
    密钥胶囊
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datakey": "86056d6d",
  "datakey_capsule": "0101240039616632303030372d323433352d343738302d613265652d65333831623732643662623802800085b4616c6c6f7765645f6163636573735f706f696e74c0ba616c6c6f7765645f646174615f73656375726974795f7a6f6e65c0a8706f6c6963794964d92466353265303566372d353839612d346261302d393539372d653738666462323161393435af76616c69646974795f706572696f64c0a776657273696f6ea476312e30038c0005004800498d83d9aea3d35fe29ca26961b94777b6826b779ba94b226a09350eef143a2131376330356539392d613463382d346335382d613238632d33356664363536626636366200000000201f1e1d1c1b1a191817161514131211100f0e0d0c0b0a0908070605040302017508fb71b660b6754a2b2643e1e3ea907a6826d960cbe6c43a0e8da59e49c1c10448003046022100940a1678a6e622110b9bc83035820b55d6d261a4d6af7ca6d2d43a1af4362ea0022100bed1d9017e12f31a4a566ae3bd1615cb8da02f8ecfadc3369619d1000c7d1347",
  "datakey_cipher": "string",
  "key_id": "17c05e99-a4c8-4c58-a28c-35fd656bf66b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
