# ShowHttpBlockTrustIpRules

查询IP黑白名单规则列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/blocktrustip-rule`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --addr
    optional    string    query    ip/ip段
  --name
    optional    string    query    规则名称
  --page
    optional    integer    query    分页查询参数，第page页
  --pagesize
    optional    integer    query    分页查询参数，每页显示pagesize条记录
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowHttpBlockTrustIpRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpBlockTrustIpRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "addr": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpBlockTrustIpRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items
    array    防护规则列表
  items.addr
    string    ip地址/地址段
  items.description
    string    规则描述
  items.followed_action_id
    string    攻击惩罚规则id
  items.id
    string    规则id
  items.ip_group
    string    -
  items.ip_group.create_time
    integer    ip地址组创建时间戳
  items.ip_group.description
    string    ip地址组描述
  items.ip_group.id
    string    ip地址组id
  items.ip_group.ips
    array    ip地址/地址段列表
  items.ip_group.name
    string    ip地址组名称
  items.ip_group.size
    integer    ip地址/地址段大小
  items.name
    string    规则名称
  items.policy_id
    string    规则所在策略id
  items.policy_name
    string    规则所在策略名称
  items.status
    integer    规则开关：
    - 0：关闭
    - 1：开启
  items.timestamp
    integer    创建规则时间戳
  items.white
    integer    - 0：拦截
    - 1：放行
    - 2：仅记录
  size
    integer    防护规则下IP/IP段数量
  total
    integer    策略下防护规则数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "addr": "string",
      "description": "string",
      "followed_action_id": "string",
      "id": "string",
      "ip_group": {
        "create_time": 0,
        "description": "string",
        "id": "string",
        "ips": [
          "string"
        ],
        "name": "string",
        "size": 0
      },
      "name": "string",
      "policy_id": "string",
      "policy_name": "string",
      "status": 0,
      "timestamp": 0,
      "white": 0
    }
  ],
  "size": 0,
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
