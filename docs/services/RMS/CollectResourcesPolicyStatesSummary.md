# CollectResourcesPolicyStatesSummary

查询用户资源的合规总结

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/resources/policy-states/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --resource_id
    optional    string    query    资源ID
  --resource_name
    optional    string    query    资源名称
```

## 请求示例

1. 执行 `hcloud RMS CollectResourcesPolicyStatesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RMS CollectResourcesPolicyStatesSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id": "value",
    "resource_name": "value"
  }
}
```

```bash
hcloud RMS CollectResourcesPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
  value
    array    合规结果查询返回值
  value.compliance_state
    string    规则合规状态
  value.resource
    string    -
  value.resource.domain_id
    string    资源所属用户ID
  value.resource.region_id
    string    区域id
  value.resource.resource_id
    string    资源id
  value.resource.resource_name
    string    资源名称
  value.resource.resource_provider
    string    云服务名称
  value.resource.resource_type
    string    资源类型
  value.results
    string    -
  value.results.assignment_details
    string    -
  value.results.assignment_details.compliant_count
    integer    合规数量
  value.results.assignment_details.non_compliant_count
    integer    不合规数量
  value.results.resource_details
    string    -
  value.results.resource_details.compliant_count
    integer    合规数量
  value.results.resource_details.non_compliant_count
    integer    不合规数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "value": [
    {
      "compliance_state": "string",
      "resource": {
        "domain_id": "string",
        "region_id": "string",
        "resource_id": "string",
        "resource_name": "string",
        "resource_provider": "string",
        "resource_type": "string"
      },
      "results": {
        "assignment_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        },
        "resource_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        }
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
