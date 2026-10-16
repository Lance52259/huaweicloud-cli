# CreateKeypair

创建和导入SSH密钥对

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keypair.name
    required    string    body    SSH密钥对的名称。
    - 新创建的密钥对名称不能和已有密钥对的名称相同。
    - SSH密钥对名称由英文字母、数字、下划线、中划线组成，长度不能超过255个字节
  --keypair.key_protection.encryption.kms_key_id
    optional    string    body    kms密钥的ID。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  --keypair.key_protection.encryption.kms_key_name
    optional    string    body    kms密钥的名称。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  --keypair.key_protection.encryption.type
    optional    string    body    取值范围：“kms”或“default”。
    - “default”为默认加密方式，适用于没有kms服务的局点。
    - “kms”为采用kms服务加密方式。
    若局点没有kms服务，请填“default”。
  --keypair.key_protection.private_key
    optional    string    body    导入SSH密钥对的私钥。
  --keypair.public_key
    optional    string    body    导入公钥的字符串信息。
  --keypair.scope
    optional    string    body    租户级或者用户级。domain或user。
  --keypair.type
    optional    string    body    SSH密钥对的类型。ssh或x509。
  --keypair.user_id
    optional    string    body    SSH密钥对所属的用户信息
```

## 请求示例

1. 执行 `hcloud KPS CreateKeypair --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KPS CreateKeypair --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "keypair": {
      "key_protection": {
        "encryption": {
          "kms_key_id": "value",
          "kms_key_name": "value",
          "type": "value"
        },
        "private_key": "value"
      },
      "name": "value",
      "public_key": "value",
      "scope": "value",
      "type": "value",
      "user_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KPS CreateKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypair.name
    string    SSH密钥对的名称
  keypair.type
    string    SSH密钥对的类型。ssh或x509。
  keypair.public_key
    string    SSH密钥对对应的publicKey信息
  keypair.private_key
    string    SSH密钥对对应的privateKey信息
    - 创建SSH密钥对时，响应中包括private_key的信息。
    - 导入SSH密钥对时，响应中不包括private_key的信息。
  keypair.fingerprint
    string    SSH密钥对应指纹信息
  keypair.user_id
    string    SSH密钥对所属的用户信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypair": {
    "fingerprint": "49:ef:73:2b:9b:7f:2e:0c:58:d3:e3:42:8e:28:04:3b",
    "name": "demo",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----...",
    "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQAB...",
    "type": "ssh",
    "user_id": "e4f380899b1248918f3d37098dc63746"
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
