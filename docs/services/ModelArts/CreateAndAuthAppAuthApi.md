# CreateAndAuthAppAuthApi

注册API并将API授权给APP，只有对服务有更新权限的华为云用户可以调用。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/services/{{service_id}}/app-auth-api`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务编号，可通过查询服务列表获取。
  --apps.[N].app_id
    optional    string    body    APP的编号，可通过查询APP列表获取。
  --workspace_id
    optional    string    body    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts CreateAndAuthAppAuthApi --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api.api_id
    string    API编号。
  api.api_method
    string    请求方式包含GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY，固定返回ANY。
  api.api_name
    string    API名称。
  api.api_remark
    string    API描述。字符长度不超过255。
  api.auth_type
    string    API的认证方式。枚举值如下：
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
  api.predict_url
    string    预测地址。
  api.service_id
    string    服务编号。
  api.service_name
    string    服务名称。
  api.support_app_code
    boolean    是否支持APP CODE。
  auth_result.[N].api_id
    string    API的编号。
  auth_result.[N].app_id
    string    APP的编号，可通过查询APP列表获取。
  auth_result.[N].auth_id
    string    授权编号，授权失败时为空。
  auth_result.[N].reason
    string    授权或者取消授权失败原因，授权成功时为空。
  auth_result.[N].success
    boolean    授权或者取消授权是否成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api": {
    "api_id": "b9c78dbb50d04230aab90e35e141fccf",
    "api_method": "ANY",
    "api_name": "infer_456963f1737c4de08bee5b4f6f3a8fa3",
    "predict_url": "https://d566c7efafe04a26a83d3a8475602ee3.apig.xxxxxx.com/v1/infers/456963f1-737c-4de0-8bee-5b4f6f3a8fa3",
    "service_id": "456963f1-737c-4de0-8bee-5b4f6f3a8fa3",
    "service_name": "service-129c-test",
    "support_app_code": true
  },
  "auth_result": [
    {
      "api_id": "b9c78dbb50d04230aab90e35e141fccf",
      "app_id": "e2fb64be3be9418bb0f570c60f0ed93f",
      "success": true
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
