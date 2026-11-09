# ChangeApplicationConfiguration

通过此API修改应用配置信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cas/applications/{{application_id}}/configuration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --configuration.env.[N].name
    required    string    body    环境变量名称。
  --configuration.env.[N].value
    required    string    body    环境变量取值。
  --environment_id
    required    string    body    环境ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configuration": {
      "env": [
        {
          "name": "string",
          "value": "string"
        }
      ]
    },
    "environment_id": "string"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    应用ID。
  environment_id
    string    环境ID。
  configuration.env.[N].name
    string    环境变量名称。
  configuration.env.[N].value
    string    环境变量取值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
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
