# CreateFunctionApp

创建应用程序（该功能目前仅支持华北-北京四、华东-上海一）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/applications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agency_name
    optional    string    body    委托名称
  --description
    optional    string    body    应用描述
  --enterprise_project_id
    optional    string    body    企业项目ID
  --name
    optional    string    body    应用名称
  --params.{*}
    optional    string    body    模板参数
  --template_id
    optional    string    body    应用使用的模板ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph CreateFunctionApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateFunctionApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "params": {
      "{*}": "value"
    },
    "template_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph CreateFunctionApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    应用id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "cca14689-2a40-425a-86f8-14556a0fff9c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
