# ShowQuotasInfo

查询EC相关的指定租户的配额

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/enterprise-connect/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud EC ShowQuotasInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 10000,
        "min": 80,
        "quota": 1000,
        "type": "ieg_num_limit",
        "used": 115
      },
      {
        "max": 100,
        "min": 10,
        "quota": 60,
        "type": "ecn_num_limit",
        "used": 51
      },
      {
        "max": 2000,
        "min": 2000,
        "quota": 2000,
        "type": "ecn_standard_bandwidth_limit",
        "unit": "Mbit/s",
        "used": 1000
      },
      {
        "max": 10000,
        "min": 2000,
        "quota": 10000,
        "type": "ecn_professional_bandwidth_limit",
        "unit": "Mbit/s",
        "used": 1000
      },
      {
        "max": 1000,
        "min": 50,
        "quota": 50,
        "type": "route_limit",
        "used": 0
      }
    ]
  }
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
### 错误响应示例（HTTP 404）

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
