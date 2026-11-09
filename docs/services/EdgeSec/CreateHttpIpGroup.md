# CreateHttpIpGroup

创建IP地址组

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`POST /v1/edgesec/configuration/http/ip-groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ips
    required    string    body    IP地址/IP段，以英文逗号分隔，最多配置200个IP/IP段
  --name
    required    string    body    IP地址组名称
  --description
    optional    string    body    IP地址组备注，最长512字符
```

## 请求示例

```bash
hcloud EdgeSec CreateHttpIpGroup --cli-profile=profileName --ips=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    IP地址组id
  name
    string    IP地址组名称
  ips
    string    IP地址/地址段
  size
    string    IP地址/地址段大小
  description
    string    IP地址组备注
  timestamp
    integer    创建IP地址组的时间
  rules.[N].rule_id
    string    策略下的规则id
  rules.[N].rule_name
    string    策略下的规则名称
  rules.[N].policy_id
    string    策略id
  rules.[N].policy_name
    string    策略名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "string",
  "id": "string",
  "ips": "string",
  "name": "string",
  "rules": [
    {
      "policy_id": "string",
      "policy_name": "string",
      "rule_id": "string",
      "rule_name": "string"
    }
  ],
  "size": "string",
  "timestamp": 0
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
