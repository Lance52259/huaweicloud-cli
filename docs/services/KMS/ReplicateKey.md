# ReplicateKey

将本区域的密钥复制到指定区域。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/kms/keys/{{key_id}}/replicate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    path    待复制的密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --key_alias
    required    string    body    指定复制出的新密钥的别名。
  --key_id
    required    string    body    待复制的密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --replica_project_id
    required    string    body    指定复制出的新密钥的项目ID。
  --replica_region
    required    string    body    复制密钥的目的区域编码。如cn-north-4。
  --enterprise_project_id
    optional    string    body    指定复制出的新密钥的企业多项目ID。
    - 用户未开通企业多项目时，不需要输入该字段。
    - 用户开通企业多项目时，创建资源可以输入该字段。若用户户不输入该字段，默认创建属于默认企业多项目ID（ID为“0”）的资源。
    注意：若用户没有默认企业多项目ID（ID为“0”）下的创建权限，则接口报错。
  --key_description
    optional    string    body    指定复制出的新密钥的描述信息。
  --tags.[N].key
    optional    string    body    键。
    最大长度36个unicode字符。 key不能为空。不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
  --tags.[N].value
    optional    string    body    值。
    每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
```

## 请求示例

1. 执行 `hcloud KMS ReplicateKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ReplicateKey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "key_alias": "value",
    "key_description": "value",
    "key_id": "value",
    "replica_project_id": "value",
    "replica_region": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "key_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ReplicateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    复制出的密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  domain_id
    string    用户域ID。
  region
    string    复制出的密钥所在区域编码。如cn-north-4。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "3bab8e245e854f68af5967c00dd43127",
  "key_id": "8e85c00f-f7d0-47c9-ac96-548f977d16ba",
  "region": "cn-north-4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
