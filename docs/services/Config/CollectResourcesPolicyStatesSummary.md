# CollectResourcesPolicyStatesSummary

查询用户资源的合规总结

- 云服务：Config（Config）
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

1. 执行 `hcloud Config CollectResourcesPolicyStatesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CollectResourcesPolicyStatesSummary --skeleton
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
hcloud Config CollectResourcesPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "compliance_state": "NonCompliant",
      "resource": {
        "domain_id": "e74e043fab784a45ad88f5ef6a4bcffc",
        "region_id": "global",
        "resource_id": "011414082b134059b1c5eafe0697cd15",
        "resource_name": "ServiceLinkedAgencyForSecMaster",
        "resource_provider": "iam",
        "resource_type": "agencies"
      },
      "results": {
        "assignment_details": {
          "compliant_count": null,
          "non_compliant_count": 1
        },
        "resource_details": null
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
