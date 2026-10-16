# ShowAggregatePolicyStateComplianceSummary

查询聚合器中一个或多个帐户的合规和不合规规则数。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-states/compliance-summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --aggregator_id
    required    string    body    资源聚合器ID
  --account_id
    optional    string    body    源帐号ID
  --group_by_key
    optional    string    body    用于对资源计数进行分组的键（DOMAIN）。
```

## 请求示例

1. 执行 `hcloud Config ShowAggregatePolicyStateComplianceSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregatePolicyStateComplianceSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_id": "value",
    "aggregator_id": "value",
    "group_by_key": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregatePolicyStateComplianceSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "assignment_details": {
        "compliant_count": 0,
        "non_compliant_count": 1
      },
      "group_account_name": "demo1",
      "group_name": "39f4a9434e0c4bf3806e5aff54adea39",
      "resource_details": {
        "compliant_count": null,
        "non_compliant_count": 70
      }
    },
    {
      "assignment_details": {
        "compliant_count": 1,
        "non_compliant_count": 0
      },
      "group_account_name": "demo2",
      "group_name": "789d4ac10eda4d9b8e090f5c2b1e4459",
      "resource_details": {
        "compliant_count": null,
        "non_compliant_count": 0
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
