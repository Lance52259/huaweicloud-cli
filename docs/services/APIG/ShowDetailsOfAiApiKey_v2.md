# ShowDetailsOfAiApiKey

查看AIAPIKey详情。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/ai-api-keys/{{ai_api_key_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ai_api_key_id
    required    string    path    AIAPIKey编号。
  --app_id
    required    string    path    凭据编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
```

## 请求示例

```bash
hcloud APIG ShowDetailsOfAiApiKey/v2 --cli-profile=profileName --project_id=value --ai_api_key_id=value --app_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "ai_api_key": "fdc8d90a30174460a91ddacfa54d6f04c92e523a85cc4a1894f87cb13b6f572a",
  "alias": "test1",
  "app_id": "9ed8b7fe84224de681e7d7a5587e76dc",
  "create_time": "2020-07-24T02:31:45Z",
  "id": "b3d34f746d0847fb95138670e10207ed"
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
