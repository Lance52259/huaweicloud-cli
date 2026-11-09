# ShowApplicationInfo

此API通过应用ID获取应用详细信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/applications/{{application_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud ServiceStage ShowApplicationInfo/v3 --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用ID。
  name
    string    应用名称。
  component_count
    integer    组件个数。
  creator
    string    创建人。
  project_id
    string    项目ID。
  enterprise_project_id
    string    企业项目ID。
  create_time
    integer    创建时间。
  update_time
    integer    修改时间。
  description
    string    应用描述。
  labels.[N].key
    string    标签名称。
  labels.[N].value
    string    标签值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "component_count": 2,
  "create_time": 1571110516233,
  "creator": "demo_user",
  "description": "application_description",
  "enterprise_project_id": "0",
  "id": "14356608-381b-4700-9b2b-0a2f115fd5b7",
  "labels": [
    {
      "key": "application1",
      "value": "value1"
    }
  ],
  "name": "application_name",
  "project_id": "4c5fac143bc3459fae56789ead33a78a",
  "update_time": 1571110516233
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
