# CreateKey

创建用户主密钥，用户主密钥可以为对称密钥或非对称密钥。
- 对称密钥为长度为256位AES密钥或者128位SM4密钥，可用于小量数据的加密或者用于加密数据密钥。
- 非对称密钥可以为RSA密钥对或者ECC密钥对（包含SM2密钥对），可用于加解密数据、数字签名及验签。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/create-key`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_alias
    required    string    body    非默认主密钥别名，取值范围为1到255个字符，满足正则匹配“^[a-zA-Z0-9:/_-]{1,255}$”，且不与系统服务创建的默认主密钥别名重名。
  --enterprise_project_id
    optional    string    body    企业多项目ID。
    - 用户未开通企业多项目时，不需要输入该字段。
    - 用户开通企业多项目时，创建资源可以输入该字段。若用户户不输入该字段，默认创建属于默认企业多项目ID（ID为“0”）的资源。
    注意：若用户没有默认企业多项目ID（ID为“0”）下的创建权限，则接口报错。
  --key_description
    optional    string    body    密钥描述，取值0到255字符。
  --key_spec
    optional    string    body    密钥生成算法，默认为“AES_256”，枚举如下：
    - AES_256
    - SM4
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SECP256K1
    - SM2
    - ED25519
    - HMAC_256
    - HMAC_384
    - HMAC_512
    - HMAC_SM3
  --key_usage
    optional    string    body    密钥用途，对称密钥默认为“ENCRYPT_DECRYPT”，非对称密钥默认为“SIGN_VERIFY”，枚举如下：
    - ENCRYPT_DECRYPT
    - SIGN_VERIFY
  --keystore_id
    optional    string    body    密钥库ID，默认为0，使用KMS默认密钥库；设置为1，则指定管理面CDMS集群；设置为2，则指定租户面共享CDMS集群；若需指定其他CDMS集群，需先执行创建密钥库操作
  --origin
    optional    string    body    密钥来源，默认为“kms”，枚举如下：
    - kms：表示密钥材料由kms生成。
    - external：表示密钥材料由外部导入。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
  --vm_id
    optional    string    body    虚机ID，密钥创建的虚机，仅四级密评场景生效
```

## 请求示例

1. 执行 `hcloud KMS CreateKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateKey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "key_alias": "value",
    "key_description": "value",
    "key_spec": "value",
    "key_usage": "value",
    "keystore_id": "value",
    "origin": "value",
    "sequence": "value",
    "vm_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_info.key_id
    string    密钥ID。
  key_info.domain_id
    string    用户域ID。
  key_info.region_id
    string    region ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_info": {
    "domain_id": "b168fe00ff56492495a7d22974df2d0b",
    "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
