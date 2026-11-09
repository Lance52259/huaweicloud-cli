# ShowEnvironmentResources

此API用来根据环境ID查询环境资源。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/environments/{{environment_id}}/resources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --environment_id
    required    string    path    环境id
```

## 请求示例

```bash
hcloud ServiceStage ShowEnvironmentResources/v3 --cli-profile=profileName --project_id=value --environment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].id
    string    -
  resources.[N].name
    string    -
  resources.[N].type
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "id": "string",
      "name": "string",
      "type": "vpc"
    }
  ]
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
