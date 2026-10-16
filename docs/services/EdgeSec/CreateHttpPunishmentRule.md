# CreateHttpPunishmentRule

创建攻击惩罚规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`POST /v1/edgesec/configuration/http/policies/{{policy_id}}/punishment-rule`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --block_time
    required    integer    body    拦截时间，如果选择前缀为long的攻击惩罚类别，则block_time时长范围设置为301-1800;选择前缀为short的攻击惩罚类别，则block_time时长范围为0-300之间
  --category
    required    string    body    拦截类型，可选值为：long_ip_block（长时间IP拦截）、long_cookie_block（长时间Cookie拦截）、long_params_block（长时间Params拦截）、short_ip_block（短时间IP拦截）、short_cookie_block（短时间Cookie拦截）、short_params_block（短时间Params拦截）
  --description
    optional    string    body    规则描述，最长512字符
```

## 请求示例

1. 执行 `hcloud EdgeSec CreateHttpPunishmentRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec CreateHttpPunishmentRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "block_time": 1,
    "category": "value",
    "description": "value"
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud EdgeSec CreateHttpPunishmentRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  block_time
    integer    拦截时长
  category
    string    拦截类型，可选值为：long_ip_block（长时间IP拦截）、long_cookie_block（长时间Cookie拦截）、long_params_block（长时间Params拦截）、short_ip_block（短时间IP拦截）、short_cookie_block（短时间Cookie拦截）、short_params_block（短时间Params拦截）
  description
    string    规则描述
  id
    string    规则id
  policy_id
    string    规则所在策略id
  timestamp
    integer    创建规则时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "block_time": 0,
  "category": "string",
  "description": "string",
  "id": "string",
  "policy_id": "string",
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
