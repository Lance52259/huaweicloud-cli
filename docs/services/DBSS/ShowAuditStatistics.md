# ShowAuditStatistics

获取租户下所有实例的风险汇总信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/summary/risk/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DBSS ShowAuditStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  db_risk_statistics.[N].db_id
    string    数据库ID
  db_risk_statistics.[N].db_ip
    string    数据库IP
  db_risk_statistics.[N].db_name
    string    数据库名称
  db_risk_statistics.[N].high_risk
    integer    高风险总量
  db_risk_statistics.[N].instance_id
    string    实例ID
  db_risk_statistics.[N].instance_name
    string    实例名称
  db_risk_statistics.[N].low_risk
    integer    低风险总量
  db_risk_statistics.[N].medium_risk
    integer    中风险总量
  db_risk_statistics.[N].risk_rule.[N].count
    integer    数量
  db_risk_statistics.[N].risk_rule.[N].rule_name
    string    规则名称
  db_risk_statistics.[N].risk_rule.[N].rule_name_english
    string    规则英文名
  db_risk_statistics.[N].total_risk
    integer    总风险数量
  high_risk_total
    integer    高风险总量
  low_risk_total
    integer    低风险总量
  medium_risk_total
    integer    中风险总量
  project_id
    string    项目ID
  rule_risk_statistics.[N].count
    integer    数量
  rule_risk_statistics.[N].instance_risk_count.[N].count
    integer    风险数量
  rule_risk_statistics.[N].instance_risk_count.[N].db_id
    string    数据库ID
  rule_risk_statistics.[N].instance_risk_count.[N].db_ip
    string    数据库IP
  rule_risk_statistics.[N].instance_risk_count.[N].db_name
    string    数据库名称
  rule_risk_statistics.[N].instance_risk_count.[N].instance_id
    string    实例ID
  rule_risk_statistics.[N].instance_risk_count.[N].instance_name
    string    实例名称
  rule_risk_statistics.[N].rule_name
    string    规则名称
  unsupported_audit_infos.audit_infos.[N].audit_version
    string    实例版本
  unsupported_audit_infos.audit_infos.[N].server_name
    string    实例名称
  unsupported_audit_infos.support_version
    string    支持的版本
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_risk_statistics": [
    {
      "db_id": "fTZDOpgB2XtjGzFKOmK4",
      "db_ip": "10.0.147.151",
      "db_name": "zyb-test",
      "high_risk": 11,
      "instance_id": "003a3add086d5617bb0e416eac5bfffd",
      "instance_name": "DBSS-chen2504-勿删",
      "low_risk": 0,
      "medium_risk": 1,
      "risk_rule": [
        {
          "count": 11,
          "rule_name": "脏表异常生效测试",
          "rule_name_english": "脏表异常生效测试"
        },
        {
          "count": 1,
          "rule_name": "UNION联合查询SQL注入",
          "rule_name_english": "UNION_QUERY"
        }
      ],
      "total_risk": 12
    }
  ],
  "high_risk_total": 11,
  "low_risk_total": 0,
  "medium_risk_total": 1,
  "project_id": "b9351f98c724428794ba7d105fa3558d",
  "rule_risk_statistics": [
    {
      "count": 11,
      "instance_risk_count": [
        {
          "count": 11,
          "db_id": "fTZDOpgB2XtjGzFKOmK4",
          "db_ip": "10.0.147.151",
          "db_name": "zyb-test",
          "instance_id": "003a3add086d5617bb0e416eac5bfffd",
          "instance_name": "DBSS-chen2504-勿删"
        }
      ],
      "rule_name": "脏表异常生效测试"
    }
  ],
  "unsupported_audit_infos": {
    "audit_infos": [],
    "support_version": "23.11.14.095000"
  },
  "update_time": 1753427747773
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
