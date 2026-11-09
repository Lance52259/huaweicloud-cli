# CreateApplication

应用是一个功能相对完备的业务系统，由一个或多个特性相关的组件组成。

此API用来创建应用。


- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/cas/applications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    -
  --description
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --labels.[N].key
    optional    string    body    -
  --labels.[N].value
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage CreateApplication/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateApplication/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "enterprise_project_id": "string",
    "labels": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage CreateApplication/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    -
  name
    string    -
  creator
    string    -
  project_id
    string    -
  enterprise_project_id
    string    -
  create_time
    integer    创建时间。
  update_time
    integer    修改时间。
  description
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
### 错误响应示例（HTTP 400）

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
