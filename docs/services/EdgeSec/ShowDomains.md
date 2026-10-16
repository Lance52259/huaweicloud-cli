# ShowDomains

查询防护域名列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    optional    string    query    域名
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
  --limit
    optional    integer    query    查询列表每一页的条数
  --offset
    optional    integer    query    查询列表的偏移量
  --policy_name
    optional    string    query    策略名称
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowDomains --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowDomains --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_name": "value"
  }
}
```

```bash
hcloud EdgeSec ShowDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_list
    array    详细的防护域名信息
  domain_list.create_time
    integer    创建域名的时间
  domain_list.dispatch_status
    integer    - 调度状态:
    - 1：调度中
    - 2：已调度
    - 3：删除中
  domain_list.domain_name
    string    域名
  domain_list.enterprise_project_id
    string    企业项目id
  domain_list.id
    string    域名id
  domain_list.policy_id
    string    策略id
  domain_list.protect_status
    string    - 防护状态:
    - 防护中：on
    - 未防护：off
  domain_list.update_time
    integer    更新域名的时间
  domain_used_quota
    integer    域名已使用配额
  total
    integer    全部防护域名的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_list": [
    {
      "create_time": 1715389902000,
      "description": "test",
      "dispatch_status": "dispatched",
      "domain_name": "xxx.test.com",
      "enterprise_project_id": "0",
      "id": "41671f652ef2430a9cb09c3c94bfd9ce",
      "policy_id": "41671f652ef2430a9cb09c3c94bfdfg",
      "protect_status": true,
      "update_time": 1715389902000
    }
  ],
  "domain_used_quota": 0,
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
