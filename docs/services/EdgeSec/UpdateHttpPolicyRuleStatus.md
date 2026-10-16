# UpdateHttpPolicyRuleStatus

更新防护策略规则开关

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/{{rule_type}}/{{rule_id}}/status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    防护策略id
  --rule_id
    required    string    path    防护策略规则id
  --rule_type
    required    string    path    防护策略规则 cc-rule|access-control-rule|blocktrustip-rule|privacy-rule|ignore-rule|geoip-rule|punishment-rule
  --status
    required    integer    body    0-关闭 1-开启
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpPolicyRuleStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpPolicyRuleStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "status": 1
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value",
    "rule_type": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpPolicyRuleStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category
    string    规则类别
  description
    string    描述
  id
    string    规则id
  policyid
    string    策略id
  status
    integer    规则状态
  timestamp
    number    规则添加时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "string",
  "description": "string",
  "id": "string",
  "policyid": "string",
  "status": 0,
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
