# ListPolicyStatesStatistics

查询当前账号合规统计趋势

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-states/statistics`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
```

## 请求示例

```bash
hcloud Config ListPolicyStatesStatistics --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].total_resource_count
    integer    资源总数
  value.[N].non_compliant_resource_count
    integer    不合规资源数量
  value.[N].total_policy_count
    integer    合规规则总数
  value.[N].non_compliant_policy_count
    integer    不合规规则数量
  value.[N].statistic_date
    string    统计日期
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "value": [
    {
      "non_compliant_policy_count": 159,
      "non_compliant_resource_count": 379,
      "statistic_date": "2025-08-27",
      "total_policy_count": 196,
      "total_resource_count": 390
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
