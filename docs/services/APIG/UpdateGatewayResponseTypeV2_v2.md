# UpdateGatewayResponseTypeV2

修改分组下指定错误类型的自定义响应。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/gateway-responses/{{response_id}}/{{response_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --response_id
    required    string    path    响应编号
  --response_type
    required    string    path    错误类型
    - AUTH_FAILURE: 认证失败，IAM或APP认证校验失败
    - AUTH_HEADER_MISSING: 认证身份来源信息缺失
    - AUTHORIZER_FAILURE: 自定义认证方返回认证失败
    - AUTHORIZER_CONF_FAILURE:自定义认证方异常，通信失败、返回异常响应等错误
    - AUTHORIZER_IDENTITIES_FAILURE: 前端自定义认证的身份来源信息缺失或不合法错误
    - BACKEND_UNAVAILABLE: 后端不可用，网络不可达错误
    - BACKEND_TIMEOUT: 后端超时，与后端的网络交互超过预配置的时间错误
    - THROTTLED: API调用次数超出所配置的流量策略阈值
    - UNAUTHORIZED: 使用的凭据未被授权访问该API
    - ACCESS_DENIED: 拒绝访问，如触发配置的访问控制策略、或异常攻击检测拦截
    - NOT_FOUND: 未匹配到API错误
    - REQUEST_PARAMETERS_FAILURE: 请求参数校验失败、不支持的HTTP方法
    - DEFAULT_4XX: 其它4XX类错误
    - DEFAULT_5XX: 其它5XX类错误
    - THIRD_AUTH_FAILURE: 第三方认证方返回认证失败
    - THIRD_AUTH_IDENTITIES_FAILURE: 第三方认证的身份来源信息缺失或不合法错误
    - THIRD_AUTH_CONF_FAILURE: 第三方认证方异常，通信失败、返回异常响应等错误
    - OIDC_AUTH_TOKEN_VERIFY_FAIL: OIDC认证中token校验失败
    - OIDC_AUTH_GET_DISCOVERY_ERROR: OIDC认证中从配置的discovery处获取信息失败
    - OIDC_AUTH_CODE_FLOW_FAIL: OIDC认证中授权码流程处理失败
    - JWT_AUTH_FAILURE: JWT认证中token校验失败
    - ORCHESTRATION_PARAMETER_NOT_FOUND: 参数编排失败，请求中没有待编排的入参
    - ORCHESTRATION_FAILURE: 参数编排失败，没有编排规则匹配成功
  --body
    optional    string    body    响应的Body模板
  --headers.[N].key
    optional    string    body    分组自定义响应的响应头的key，支持英文字母、数字和中划线，长度为1到128位
  --headers.[N].value
    optional    string    body    分组自定义响应的响应头的value，为长度为1到1024位的字符串
  --status
    optional    integer    body    响应的HTTP状态码。范围为200-599，但不允许为444。
```

## 请求示例

1. 执行 `hcloud APIG UpdateGatewayResponseTypeV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateGatewayResponseTypeV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "body": "value",
    "headers": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "status": 1
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value",
    "response_id": "value",
    "response_type": "value"
  }
}
```

```bash
hcloud APIG UpdateGatewayResponseTypeV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}.status
    integer    响应的HTTP状态码。范围为200-599，但不允许为444。
  {*}.body
    string    响应的Body模板
  {*}.headers.[N].key
    string    分组自定义响应的响应头的key，支持英文字母、数字和中划线，长度为1到128位
  {*}.headers.[N].value
    string    分组自定义响应的响应头的value，为长度为1到1024位的字符串
  {*}.default
    boolean    是否为默认响应
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ACCESS_DENIED": {
    "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
    "default": true,
    "status": 403
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:group_id. Please refer to the support documentation"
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
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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
