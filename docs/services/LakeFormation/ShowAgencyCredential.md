# ShowAgencyCredential

查询委托凭据。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/agency/credential`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_type
    optional    string    query    委托类型：TABLE_SERVICE_TRUST-表服务委托。
```

## 请求示例

```bash
hcloud LakeFormation ShowAgencyCredential --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_type
    string    委托类型：TABLE_SERVICE_TRUST-表服务委托。
  agency_name
    string    委托名称
  security_token
    string    security token
  expires_at
    string    token到期时间
  issued_at
    string    token下发时间
  access
    string    ak
  secret
    string    sk
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "table_trust",
  "agency_type": "TABLE_SERVICE_TRUST",
  "expires_at": "string",
  "issued_at": "string",
  "token": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "error_code": "403",
    "error_msg": "failed",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
