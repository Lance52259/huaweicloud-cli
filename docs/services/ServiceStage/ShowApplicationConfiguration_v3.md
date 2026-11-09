# ShowApplicationConfiguration

此API通过应用ID获取应用配置信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/applications/{{application_id}}/configuration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --environment_id
    optional    string    query    环境id，如果不提供则查找所有环境
```

## 请求示例

```bash
hcloud ServiceStage ShowApplicationConfiguration/v3 --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration.[N].application_id
    string    -
  configuration.[N].environment_id
    string    -
  configuration.[N].configuration.env.[N].name
    string    environment name
  configuration.[N].configuration.env.[N].value
    string    environment value
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration": [
    {
      "application_id": "fdd7889d-eef8-4db1-befc-7037b02d949e",
      "configuration": {
        "env": [
          {
            "name": "app-env",
            "value": "env"
          }
        ]
      },
      "environment_id": "0fa75dfe-0d32-4bc1-848b-8008cf3f2567"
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
