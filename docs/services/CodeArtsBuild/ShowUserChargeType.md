# ShowUserChargeType

查询当前租户（计费）类型。

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/domain/charge-type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowUserChargeType --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.type
    string    套餐类型
  result.charge_type
    string    计费类型
  result.main_resource_list.[N].status
    string    状态
  result.main_resource_list.[N].service_type
    string    服务类型
  result.main_resource_list.[N].resource_type
    string    资源类型
  result.main_resource_list.[N].resource_spec_code
    string    资源包类型
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "charge_type": "effective_business_service",
    "main_resource_list": [
      {
        "resource_spec_code": "codearts.china.enterprise",
        "resource_type": "hws.resource.type.codearts.combo",
        "service_type": "hws.service.type.devcloud",
        "status": "normal"
      }
    ],
    "type": "charge_type"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
