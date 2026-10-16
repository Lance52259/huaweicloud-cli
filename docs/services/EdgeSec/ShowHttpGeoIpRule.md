# ShowHttpGeoIpRule

查询地理位置规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/geoip-rule/{{rule_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --rule_id
    required    string    path    防护规则id
```

## 请求示例

```bash
hcloud EdgeSec ShowHttpGeoIpRule --cli-profile=profileName --policy_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    规则描述
  geo_ip
    string    地理位置
  geo_tag_list
    array    地理位置列表
  id
    string    规则id
  name
    string    规则名称
  policy_name
    string    规则所在策略名称
  policyid
    string    规则所在策略id
  status
    integer    规则开关状态
  timestamp
    integer    创建规则时间戳
  white
    integer    拦截/放行/仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
