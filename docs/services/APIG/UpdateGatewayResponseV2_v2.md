# UpdateGatewayResponseV2

修改分组自定义响应

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/gateway-responses/{{response_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --response_id
    required    string    path    响应编号
  --name
    required    string    body    响应名称。支持英文、数字、下划线、中划线，1-64个字符。
  --responses.{*}.body
    optional    string    body    响应的Body模板
  --responses.{*}.headers.[N].key
    optional    string    body    分组自定义响应的响应头的key，支持英文字母、数字和中划线，长度为1到128位
  --responses.{*}.headers.[N].value
    optional    string    body    分组自定义响应的响应头的value，为长度为1到1024位的字符串
  --responses.{*}.status
    optional    integer    body    响应的HTTP状态码。范围为200-599，但不允许为444。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG UpdateGatewayResponseV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateGatewayResponseV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "string",
    "responses": {
      "{*}": {
        "body": "string",
        "headers": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "status": 0
      }
    }
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value",
    "response_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG UpdateGatewayResponseV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    响应名称
  responses.{*}.status
    integer    响应的HTTP状态码。范围为200-599，但不允许为444。
  responses.{*}.body
    string    响应的Body模板
  responses.{*}.headers.[N].key
    string    分组自定义响应的响应头的key，支持英文字母、数字和中划线，长度为1到128位
  responses.{*}.headers.[N].value
    string    分组自定义响应的响应头的value，为长度为1到1024位的字符串
  responses.{*}.default
    boolean    是否为默认响应
  id
    string    响应ID
  default
    boolean    是否为分组默认响应
  create_time
    string    创建时间
  update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-08-12T06:52:02Z",
  "default": false,
  "id": "e839b367e10f4ab19d1c5008e476b83a",
  "name": "response_demo",
  "responses": {
    "ACCESS_DENIED": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 403
    },
    "AUTHORIZER_CONF_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 500
    },
    "AUTHORIZER_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 500
    },
    "AUTHORIZER_IDENTITIES_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "AUTH_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "AUTH_HEADER_MISSING": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "BACKEND_TIMEOUT": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 504
    },
    "BACKEND_UNAVAILABLE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 502
    },
    "DEFAULT_4XX": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true
    },
    "DEFAULT_5XX": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true
    },
    "JWT_AUTH_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "NOT_FOUND": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 404
    },
    "OIDC_AUTH_CODE_FLOW_FAIL": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "OIDC_AUTH_GET_DISCOVERY_ERROR": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 400
    },
    "OIDC_AUTH_TOKEN_VERIFY_FAIL": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "REQUEST_PARAMETERS_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 400
    },
    "THIRD_AUTH_CONF_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 500
    },
    "THIRD_AUTH_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "THIRD_AUTH_IDENTITIES_FAILURE": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    },
    "THROTTLED": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 429
    },
    "UNAUTHORIZED": {
      "body": "{\"error_code\":\"$context.error.code\",\"error_msg\":\"$context.error.message\",\"request_id\":\"$context.requestId\"}",
      "default": true,
      "status": 401
    }
  },
  "update_time": "2020-08-12T15:22:21.929863859+08:00"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
