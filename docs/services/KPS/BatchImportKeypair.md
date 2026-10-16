# BatchImportKeypair

批量导入SSH密钥对,单次批量导入不得超过10条记录。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs/batch-import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].keypair.key_protection.encryption.kms_key_id
    optional    string    body    kms密钥的ID。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  --[N].keypair.key_protection.encryption.kms_key_name
    optional    string    body    kms密钥的名称。
     - 若“type”为“kms”，则必须填入"kms_key_name"或"kms_key_id"。
  --[N].keypair.key_protection.encryption.type
    optional    string    body    取值范围：“kms”或“default”。
    - “default”为默认加密方式，适用于没有kms服务的局点。
    - “kms”为采用kms服务加密方式。
    若局点没有kms服务，请填“default”。
  --[N].keypair.key_protection.private_key
    optional    string    body    导入SSH密钥对的私钥。
  --[N].keypair.name
    optional    string    body    SSH密钥对的名称。
    - 新创建的密钥对名称不能和已有密钥对的名称相同。
    - SSH密钥对名称由英文字母、数字、下划线、中划线组成，长度不能超过255个字节
  --[N].keypair.public_key
    optional    string    body    导入公钥的字符串信息。
  --[N].keypair.scope
    optional    string    body    租户级或者用户级。domain或user。
  --[N].keypair.type
    optional    string    body    SSH密钥对的类型。ssh或x509。
  --[N].keypair.user_id
    optional    string    body    SSH密钥对所属的用户信息
```

## 请求示例

1. 执行 `hcloud KPS BatchImportKeypair --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KPS BatchImportKeypair --skeleton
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
hcloud KPS BatchImportKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_keypairs.[N].keypair_name
    string    SSH密钥对名称
  failed_keypairs.[N].failed_reason
    string    导入失败的原因
  succeeded_keypairs.[N].keypair.name
    string    SSH密钥对的名称
  succeeded_keypairs.[N].keypair.type
    string    SSH密钥对的类型。ssh或x509。
  succeeded_keypairs.[N].keypair.public_key
    string    SSH密钥对对应的publicKey信息
  succeeded_keypairs.[N].keypair.private_key
    string    SSH密钥对对应的privateKey信息
    - 创建SSH密钥对时，响应中包括private_key的信息。
    - 导入SSH密钥对时，响应中不包括private_key的信息。
  succeeded_keypairs.[N].keypair.fingerprint
    string    SSH密钥对应指纹信息
  succeeded_keypairs.[N].keypair.user_id
    string    SSH密钥对所属的用户信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_keypairs": [
    {
      "failed_reason": "{\"error_code\":\"KPS.7004\", \"error_msg\":\"Key pair 'demo3' already exists.\"}",
      "keypair_name": "demo3"
    }
  ],
  "succeeded_keypairs": [
    {
      "keypair": {
        "fingerprint": "SHA256:Wm91+h496cPk5JleSp4RdD2n4Z/5KdlDeD51lmiZ11M",
        "name": "demo2",
        "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAAA... Generated-by-Nova\n",
        "type": "ssh",
        "user_id": "6c2a33b1b8474d0dbac0a24297127525"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
