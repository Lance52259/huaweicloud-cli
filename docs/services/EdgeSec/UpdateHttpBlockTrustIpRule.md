# UpdateHttpBlockTrustIpRule

更新IP黑白名单规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/blocktrustip-rule/{{rule_id}}`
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
  --name
    required    string    body    规则名称
  --white
    required    integer    body    - 0：拦截
    - 1：放行
    - 2：仅记录
  --addr
    optional    string    body    ip地址/地址段；ip地址/地址段或者ip地址组id至少有一个
  --description
    optional    string    body    规则描述，最长512字符
  --followed_action_id
    optional    string    body    攻击惩罚规则id
  --ip_group_id
    optional    string    body    ip地址组id；ip地址/地址段或者ip地址组id至少有一个
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpBlockTrustIpRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpBlockTrustIpRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "addr": "value",
    "description": "value",
    "followed_action_id": "value",
    "ip_group_id": "value",
    "name": "value",
    "white": 1
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpBlockTrustIpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  addr
    string    ip地址/地址段
  description
    string    规则描述
  followed_action_id
    string    攻击惩罚规则id
  id
    string    规则id
  ip_group
    string    -
  ip_group.create_time
    integer    ip地址组创建时间戳
  ip_group.description
    string    ip地址组描述
  ip_group.id
    string    ip地址组id
  ip_group.ips
    array    ip地址/地址段列表
  ip_group.name
    string    ip地址组名称
  ip_group.size
    integer    ip地址/地址段大小
  name
    string    规则名称
  policy_id
    string    规则所在策略id
  policy_name
    string    规则所在策略名称
  status
    integer    规则开关：
    - 0：关闭
    - 1：开启
  timestamp
    integer    创建规则时间戳
  white
    integer    - 0：拦截
    - 1：放行
    - 2：仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
