# ShowAggregatePolicyStateComplianceSummary

查询聚合器中一个或多个帐户的合规和不合规规则数。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-states/compliance-summary`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowAggregatePolicyStateComplianceSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregatePolicyStateComplianceSummary --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_id": "string",
    "aggregator_id": "string",
    "group_by_key": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowAggregatePolicyStateComplianceSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].resource_details.compliant_count
    integer    合规数量
  results.[N].resource_details.non_compliant_count
    integer    不合规数量
  results.[N].assignment_details.compliant_count
    integer    合规数量
  results.[N].assignment_details.non_compliant_count
    integer    不合规数量
  results.[N].group_name
    string    分组名称
  results.[N].group_account_name
    string    帐号名称
```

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
