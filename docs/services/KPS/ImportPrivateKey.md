# ImportPrivateKey

导入私钥到指定密钥对。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs/private-key/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keypair.key_protection.encryption.type
    required    string    body    取值范围：“kms”或“default”。
    - “default”为默认加密方式，适用于没有kms服务的局点。
    - “kms”为采用kms服务加密方式。
    若局点没有kms服务，请填“default”。
  --keypair.key_protection.private_key
    required    string    body    导入SSH密钥对的私钥。
  --keypair.name
    required    string    body    SSH密钥对的名称。 - 新创建的密钥对名称不能和已有密钥对的名称相同。 - SSH密钥对名称由英文字母、数字、下划线、中划线组成，长度不能超过64个字节
  --keypair.key_protection.encryption.kms_key_id
    optional    string    body    kms密钥的ID。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  --keypair.key_protection.encryption.kms_key_name
    optional    string    body    kms密钥的名称。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  --keypair.user_id
    optional    string    body    SSH密钥对所属的用户信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KPS ImportPrivateKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KPS ImportPrivateKey --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "keypair": {
      "key_protection": {
        "encryption": {
          "kms_key_id": "string",
          "kms_key_name": "string",
          "type": "default"
        },
        "private_key": "string"
      },
      "name": "string",
      "user_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KPS ImportPrivateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypair.name
    string    SSH密钥对的名称。 - 新创建的密钥对名称不能和已有密钥对的名称相同。 - SSH密钥对名称由英文字母、数字、下划线、中划线组成,长度不能超过64个字节。
  keypair.user_id
    string    SSH密钥对所属的用户信息
  keypair.key_protection.private_key
    string    导入SSH密钥对的私钥。
  keypair.key_protection.encryption.type
    string    取值范围：“kms”或“default”。
    - “default”为默认加密方式，适用于没有kms服务的局点。
    - “kms”为采用kms服务加密方式。
    若局点没有kms服务，请填“default”。
  keypair.key_protection.encryption.kms_key_name
    string    kms密钥的名称。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  keypair.key_protection.encryption.kms_key_id
    string    kms密钥的ID。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypair": {
    "name": "demo2"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
