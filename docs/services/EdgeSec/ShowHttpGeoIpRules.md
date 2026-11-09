# ShowHttpGeoIpRules

查询地理位置规则列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/geoip-rule`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_id
    required    string    path    策略id
  --page
    optional    integer    query    分页查询参数，第page页
  --pagesize
    optional    integer    query    分页查询参数，每页显示pagesize条记录
```

## 请求示例

```bash
hcloud EdgeSec ShowHttpGeoIpRules --cli-profile=profileName --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    策略下防护规则数量
  items.[N].id
    string    规则id
  items.[N].name
    string    规则名称
  items.[N].policyid
    string    规则所在策略id
  items.[N].policy_name
    string    规则所在策略名称
  items.[N].timestamp
    integer    创建规则时间戳
  items.[N].description
    string    规则描述
  items.[N].status
    integer    规则开关状态
  items.[N].geo_ip
    string    地理位置
  items.[N].geo_tag_list.[N]
    array<string>    地理位置列表
  items.[N].white
    integer    拦截/放行/仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "description": "string",
      "geo_ip": "string",
      "geo_tag_list": [
        "string"
      ],
      "id": "string",
      "name": "string",
      "policy_name": "string",
      "policyid": "string",
      "status": 0,
      "timestamp": 0,
      "white": 0
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
