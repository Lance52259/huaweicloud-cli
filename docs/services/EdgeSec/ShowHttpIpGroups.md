# ShowHttpIpGroups

查询IP地址组列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/ip-groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
  --ip
    optional    string    query    IP地址/地址段
  --name
    optional    string    query    IP地址组名称
  --page
    optional    integer    query    分页查询参数，第page页
  --pagesize
    optional    integer    query    分页查询参数，每页显示pagesize条记录
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EdgeSec ShowHttpIpGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpIpGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "ip": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EdgeSec ShowHttpIpGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items
    array    详细的IP地址组信息
  items.description
    string    IP地址组备注
  items.id
    string    IP地址组id
  items.ips
    string    IP地址/地址段
  items.name
    string    IP地址组名称
  items.rules
    array    使用IP地址组的策略和规则列表
  items.rules.policy_id
    string    策略id
  items.rules.policy_name
    string    策略名称
  items.rules.rule_id
    string    策略下的规则id
  items.rules.rule_name
    string    策略下的规则名称
  items.size
    string    IP地址/地址段大小
  items.timestamp
    integer    创建IP地址组的时间
  total
    integer    全部IP地址组的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
