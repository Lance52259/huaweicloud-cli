# ShowEnvironmentInfo

此API通过环境ID获取环境详细信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/environments/{{environment_id}}`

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
hcloud ServiceStage ShowEnvironmentInfo/v3 --cli-profile=profileName --project_id=value --environment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    环境id
  project_id
    string    -
  name
    string    环境名称
  description
    string    环境描述
  enterprise_project_id
    string    企业项目id
  vpc_id
    string    虚拟私有云id
  creator
    string    创建者
  create_time
    integer    创建时间。
  update_time
    integer    更新时间。
  deploy_mode
    string    环境类型
  resources.[N].id
    string    -
  resources.[N].name
    string    -
  resources.[N].type
    string    -
  labels.[N].key
    string    -
  labels.[N].value
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "creator": "string",
  "deploy_mode": "container",
  "description": "string",
  "enterprise_project_id": "string",
  "id": "string",
  "labels": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "name": "string",
  "resources": [
    {
      "id": "string",
      "name": "string",
      "type": "vpc"
    }
  ],
  "update_time": 0,
  "vpc_id": "string"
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
