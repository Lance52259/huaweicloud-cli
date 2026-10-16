# ShowAuditRuleRiskNew

查询指定风险规则策略

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/{{instance_id}}/rule/risk/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：
    风险策略ID。可通过查询风险规则策略接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询风险规则策略接口值为准，字符长度16-64。
    **默认取值**：
    不涉及
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud DBSS ShowAuditRuleRiskNew --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    风险规则ID
  rule_name
    string    风险名称
  status
    string    风险规则状态
    - OFF：禁用
    - ON：启用
  action
    string    操作集合, 中间逗号分隔。
    LOGIN,CREATE_TABLE,CREATE_TABLESPACE,DROP_TABLE, DROP_TABLESPACE,DELETE,INSERT,INSERT_SELECT,SELECT,SELECT_FOR_UPDATE, UPDATE,CREATE_USER,DROP_USER,GRANT,OPERATE ALL
  schemas.[N].schema
    string    schema名称
  schemas.[N].table
    string    表名
  schemas.[N].column
    string    列名
  rank
    integer    风险规则优先级。数字越小优先级越高。
  ignore_case
    boolean    是否忽略大小写
  risk_level
    string    风险级别
    - LOW：低
    - MEDIUM：中
    - HIGH：高
    - NO_RISK：无风险
  db_ids
    string    数据库id，中间逗号分隔（单个id 小于256位）
  execution_symbol
    string    执行时长对执行时长阈值的关系
    - GREATER：大于
    - EQUAL：等于
    - LESS：小于
    - GREATER_EQUAL：大于等于
    - LESS_EQUAL：小于等于
    - NO_MATCH：不匹配
  execution_time
    integer    设定的执行时长阈值
  affect_symbol
    string    影响行数对行数阈值的关系： 
    - GREATER：大于
    - EQUAL：等于
    - LESS：小于
    - GREATER_EQUAL：大于等于
    - LESS_EQUAL：小于等于
    - NO_MATCH：不匹配
  affect_rows
    integer    设定的影响行数阈值
  client_ips
    string    客户端IP段: IP-IP格式，或IP/XX 格式。 各个IP段使用逗号连接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "LOGIN,SELECT,INSERT",
  "affect_rows": 30,
  "affect_symbol": "GREATER",
  "client_ips": "192.168.0.1",
  "db_ids": "11111,22222",
  "execution_symbol": "GREATER",
  "execution_time": 10000,
  "ignore_case": false,
  "rank": 6,
  "risk_level": "MEDIUM",
  "rule_id": "AWT0HznX7At9UslqwTfm",
  "rule_name": "risk_rule_name_00",
  "schemas": [
    {
      "column": null,
      "schema": "dbss_audit",
      "table": null
    }
  ],
  "status": "OFF"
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
