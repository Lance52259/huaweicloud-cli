# ListResourceTagsV5

该接口可以用于获取指定资源的所有标签。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/{{resource_type}}/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    资源ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --resource_type
    required    string    path    资源类型，可以为“信任委托”（trust agency）或“IAM用户”（user）或“身份提供商”（provider）。
```

## 请求示例

```bash
hcloud IAM ListResourceTagsV5/v5 --cli-profile=profileName --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "tag_key": "key",
      "tag_value": "value"
    }
  ]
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
