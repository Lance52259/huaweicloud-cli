# ShowHttpBlockTrustIpRules

查询IP黑白名单规则列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/blocktrustip-rule`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud EdgeSec ShowHttpBlockTrustIpRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpBlockTrustIpRules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EdgeSec ShowHttpBlockTrustIpRules --cli-profile=profileName --cli-jsonInput=request.json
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
  items.[N].policy_id
    string    规则所在策略id
  items.[N].policy_name
    string    规则所在策略名称
  items.[N].timestamp
    integer    创建规则时间戳
  items.[N].description
    string    规则描述
  items.[N].status
    integer    规则开关：
    - 0：关闭
    - 1：开启
  items.[N].addr
    string    ip地址/地址段
  items.[N].white
    integer    - 0：拦截
    - 1：放行
    - 2：仅记录
  items.[N].followed_action_id
    string    攻击惩罚规则id
  items.[N].ip_group.id
    string    ip地址组id
  items.[N].ip_group.name
    string    ip地址组名称
  items.[N].ip_group.ips.[N]
    array<string>    ip地址/地址段列表
  items.[N].ip_group.size
    integer    ip地址/地址段大小
  items.[N].ip_group.description
    string    ip地址组描述
  items.[N].ip_group.create_time
    integer    ip地址组创建时间戳
  size
    integer    防护规则下IP/IP段数量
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
