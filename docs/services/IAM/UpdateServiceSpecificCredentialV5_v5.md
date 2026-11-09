# UpdateServiceSpecificCredentialV5

该接口可以用于更新服务专属凭证的状态或描述。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/users/{{user_id}}/service-specific-credentials/{{credential_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "status": "active"
  },
  "path": {
    "credential_id": "value",
    "user_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
