# CreateAiApiKey

创建AIAPIKey，适用于AI场景下的API Key认证。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/ai-api-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    凭据编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --ai_api_key
    optional    string    body    AIAPIKey值，不指定具体值时，由后台自动生成随机字符串。
    支持大小写英文字母、数字，以及+-_/=特殊字符，长度为8~128个字符。
  --alias
    optional    string    body    AIAPIKey的别名。支持大小写字母，数字，下划线，中划线，长度为1~100个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateAiApiKey/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateAiApiKey/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ai_api_key": 1234567890,
    "alias": "key_009"
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateAiApiKey/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ai_api_key
    string    AIAPIKey值，不指定具体值时，由后台自动生成随机字符串。
    支持大小写英文字母、数字，以及+-_/=特殊字符，长度为8~128个字符。
  alias
    string    AIAPIKey的别名。支持大小写字母，数字，下划线，中划线，长度为1~100个字符。
  app_id
    string    凭据编号。
  create_time
    string    创建时间。
  id
    string    AIAPIKey编号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ai_api_key": "GjOD3g80AABuuFeEJpVQADBlAjBh3UzC7i3gFxUDb5pWBz9wUcw9+8/bFZ1B",
  "alias": "test1",
  "app_id": "9ed8b7fe84224de681e7d7a5587e76dc",
  "create_time": "2020-07-24T02:37:24.835128293Z",
  "id": "32dc8ca22d1b4b9cb94022186880576b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:app_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3004",
  "error_msg": "App 9ed8b7fe84224de681e7d7a5587e76dc does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
