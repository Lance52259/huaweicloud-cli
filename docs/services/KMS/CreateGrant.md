# CreateGrant

- 功能介绍：创建授权，被授权用户可以对授权密钥进行操作。
- 说明：
   - 服务默认主密钥（密钥别名后缀为“/default”）不可以授权。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/create-grant`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --grantee_principal
    required    string    body    被授权用户ID，1~64字节，满足正则匹配“^[a-zA-Z0-9]{1，64}$”。
    例如：0d0466b00d0466b00d0466b00d0466b0
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --operations.[N]
    required    array<string>    body    授权允许的操作列表。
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
  --grantee_principal_type
    optional    string    body    授权类型。有效值：“user”，“domain”。默认值为“user”。
  --name
    optional    string    body    授权名称，取值1到255字符，满足正则匹配“^[a-zA-Z0-9:/_-]{1,255}$”。
  --retiring_principal
    optional    string    body    可退役授权的用户ID，1~64字节，满足正则匹配“^[a-zA-Z0-9]{1，64}$”。
    例如：0d0466b00d0466b00d0466b00d0466b0
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS CreateGrant --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateGrant --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "grantee_principal": "value",
    "grantee_principal_type": "value",
    "key_id": "value",
    "name": "value",
    "operations": [
      {}
    ],
    "retiring_principal": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateGrant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  grant_id
    string    授权ID，64字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "grant_id": "7c9a3286af4fcca5f0a385ad13e1d21a50e27b6dbcab50f37f30f93b8939827d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
