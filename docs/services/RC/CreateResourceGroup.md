# CreateResourceGroup

创建一个资源分组，需要当前用户有resourcecenter:group:create权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`POST /v1/resource-center/groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_name
    required    string    body    -
  --description
    optional    string    body    -
```

## 请求示例

```bash
hcloud RC CreateResourceGroup --cli-profile=profileName --group_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    uuid
  domain_id
    string    -
  group_name
    string    -
  description
    string    -
  created
    string    -
  updated
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "2024-01-17T09:39:19Z",
  "description": "我的第一个资源组",
  "domain_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
  "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
  "group_name": "资源组名称",
  "updated": "2024-01-17T09:39:19Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
