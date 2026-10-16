# ListPlatformDetails

查询平台详情。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/applications/{{application_id}}/platforms/{{platform_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用的唯一标识ID。
  --domain_id
    required    string    path    租户账号ID。
  --platform_name
    required    string    path    平台名称。当前仅支持填入hms、xiaomi、oppo。
```

## 请求示例

```bash
hcloud SMNGLOBAL ListPlatformDetails --cli-profile=profileName --application_id=value --domain_id=value --platform_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hms.client_id
    string    HMS平台的Client ID。
  hms.status
    integer    平台的验证状态。
  hms.status_description
    string    平台的验证状态说明。
  oppo.app_key
    string    OPPO PUSH发放给合法应用的AppKey
  oppo.status
    integer    平台的验证状态。
  oppo.status_description
    string    平台的验证状态说明。
  xiaomi.status
    integer    小米平台的验证状态。小米平台创建后，默认验证状态为成功。
  xiaomi.status_description
    string    小米平台的验证状态描述。
  request_id
    string    请求的唯一ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hms": {
    "client_id": 158567142,
    "status": 1,
    "status_description": "success"
  },
  "oppo": {
    "app_key": 158567142,
    "status": 1,
    "status_description": "success"
  },
  "request_id": "string",
  "xiaomi": {
    "status": 1,
    "status_description": "success"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
