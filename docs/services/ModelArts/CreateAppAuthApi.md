# CreateAppAuthApi

创建API，未将API授权给APP。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-auth/{{service_id}}/apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    API所属的服务ID。
  --api_method
    optional    string    body    请求方式包含GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY，固定返回ANY。
  --api_name
    optional    string    body    API名称。
  --api_path
    optional    string    body    API的PATH。字符长度不超过255。
  --api_remark
    optional    string    body    API描述。字符长度不超过255。
  --api_url
    optional    string    body    API的URL。字符长度不超过255。
  --auth_type
    optional    string    body    API的认证方式。
    枚举值如下：
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
  --support_app_code
    optional    boolean    body    是否支持APP CODE。
  --workspace_id
    optional    string    body    工作空间id。
```

## 请求示例

1. 执行 `hcloud ModelArts CreateAppAuthApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateAppAuthApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_method": "value",
    "api_name": "value",
    "api_path": "value",
    "api_remark": "value",
    "api_url": "value",
    "auth_type": "value",
    "support_app_code": true,
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateAppAuthApi --cli-profile=profileName --cli-jsonInput=request.json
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api": {
    "api_id": "7e0d272df0e94297b7d4046bada3f158",
    "api_method": "ANY",
    "api_name": "infer_ae20fc9fb37c48c28ebc3f3a638c9f48",
    "api_remark": "test",
    "auth_type": "APP",
    "predict_url": "https://b86b2d069324491fbd66940e4533b45c.apig.xxxxxx.com/v1/infers/ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
    "service_id": "ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
    "service_name": "service-3c02",
    "support_app_code": true
  }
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
