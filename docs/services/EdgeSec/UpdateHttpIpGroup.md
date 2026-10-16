# UpdateHttpIpGroup

更新IP地址组

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/ip-groups/{{ip_group_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ip_group_id
    required    string    path    IP地址组id
  --ips
    required    string    body    IP地址/地址段
  --name
    required    string    body    IP地址组名称
  --description
    optional    string    body    IP地址组备注，最长512字符
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpIpGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpIpGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "ips": "value",
    "name": "value"
  },
  "path": {
    "ip_group_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    IP地址组备注
  id
    string    IP地址组id
  ips
    string    IP地址/地址段
  name
    string    IP地址组名称
  rules
    array    使用IP地址组的策略和规则列表
  rules.policy_id
    string    策略id
  rules.policy_name
    string    策略名称
  rules.rule_id
    string    策略下的规则id
  rules.rule_name
    string    策略下的规则名称
  size
    string    IP地址/地址段大小
  timestamp
    integer    创建IP地址组的时间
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
