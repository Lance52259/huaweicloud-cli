# ListGrants

- 功能介绍：查询密钥的授权列表。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/list-grants`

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
  --limit
    optional    string    body    指定查询授权列表返回记录条数，如果查询记录条数小于存在的条数，响应参数“truncated”将返回“true”，表示存在分页。
    取值在授权最大个数范围以内。例如：100
  --marker
    optional    string    body    分页查询起始位置标识。
    分页查询收到的响应参数“truncated”为“true”时，可以发送连续的请求获取更多的记录条数，“marker”设置为响应的“next_marker”的值。例如：10。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS ListGrants --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ListGrants --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "key_id": "value",
    "limit": "value",
    "marker": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ListGrants --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  grants.[N].key_id
    string    密钥ID。
  grants.[N].grant_id
    string    授权ID，64字节。
  grants.[N].grantee_principal
    string    被授权用户ID，1~64字节，满足正则匹配“^[a-zA-Z0-9]{1，64}$”。
    例如：0d0466b00d0466b00d0466b00d0466b0
  grants.[N].grantee_principal_type
    string    授权类型。
    有效值：“user”，“domain”。
  grants.[N].operations.[N]
    array<string>    授权允许的操作列表。
    有效的值：“create-datakey”，“create-datakey-without-plaintext”，“encrypt-datakey”，“decrypt-datakey”，“describe-key”，“create-grant”，“retire-grant”，“encrypt-data”，“decrypt-data”。
    有效值不能仅为“create-grant”。
     - “create-datakey” 创建数据密钥
     - “create-datakey-without-plaintext” 创建不含明文数据密钥
     - “encrypt-datakey” 加密数据密钥
     - “decrypt-datakey” 解密数据密钥
     - “describe-key” 查询密钥信息
     - “retire-grant” 退役授权
     - “encrypt-data” 加密数据
     - “decrypt-data” 解密数据
  grants.[N].issuing_principal
    string    创建授权用户ID，1~64字节，满足正则匹配“^[a-zA-Z0-9]{1，64}$”。
    例如：0d0466b00d0466b00d0466b00d0466b0
  grants.[N].creation_date
    string    创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
    例如：1497341531000
  grants.[N].name
    string    授权名字，取值1到255字符，满足正则匹配“^[a-zA-Z0-9:/_-]{1,255}$”。
  grants.[N].retiring_principal
    string    可退役授权的用户ID，1~64字节，满足正则匹配“^[a-zA-Z0-9]{1，64}$”。
    例如：0d0466b00d0466b00d0466b00d0466b0
  next_marker
    string    获取下一页所需要传递的marker值。
    当“truncated”为“false”时，“next_marker”为空。
  truncated
    string    是否还有下一页：
     - “true”表示还有数据。
     - “false”表示已经是最后一页。
  total
    integer    grant总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "grants": [
    {
      "creation_date": "1597062260000",
      "grant_id": "dd3f03e9229a5e47a41be6c27a630e60d5cbdbad2be89465d63109ad034db7d8",
      "grantee_principal": "13gg44z4g2sglzk0egw0u726zoyzvrs8",
      "grantee_principal_type": "user",
      "issuing_principal": "8b961fb414344d59825ba0c8c008c815",
      "key_id": "737fd52b-36c4-4c91-972e-f6e202de9f6e",
      "name": "13gg44z4g2sglzk0egw0u726zoyzvrs8",
      "operations": [
        "create-datakey",
        "describe-key"
      ]
    }
  ],
  "next_marker": "",
  "total": 1,
  "truncated": "false"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
