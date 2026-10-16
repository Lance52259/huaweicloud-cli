# UpdateServiceSpecificCredentialV5

该接口可以用于更新服务专属凭证的状态或描述。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/users/{{user_id}}/service-specific-credentials/{{credential_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --credential_id
    required    string    path    服务专属凭证ID。
  --user_id
    required    string    path    IAM用户ID。
  --description
    optional    string    body    要设置的凭证描述。status和description至少指定一个，长度0-255，正则限制为^[^@#%&<>\\\$\^\*]*$
  --status
    optional    string    body    凭证状态。不支持用户主动设置为 Expired（Expired 仅由系统在凭证过期时自动设置）。status和description至少指定一个。
```

## 请求示例

1. 执行 `hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "status": "value"
  },
  "path": {
    "credential_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
