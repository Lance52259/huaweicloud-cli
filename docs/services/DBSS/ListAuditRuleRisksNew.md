# ListAuditRuleRisksNew

查询风险规则策略

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/{{instance_id}}/rule/risk`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于1000
    **默认取值**：
    默认值为100
  --name
    optional    string    query    风险名称
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
  --risk_levels
    optional    string    query    **参数解释**：
    风险级别
    **约束限制**：
    以取值范围为准
    **取值范围**：
    - LOW：低风险
    - MEDIUM：中风险
    - HIGH：高风险
    - NO_RISK：无风险
    **默认取值**：
    不涉及
  --support_db_classify_rule
    optional    boolean    query    **参数解释**：
    实例前端是否支持按数据库类型展示风险规则
    **约束限制**：
    以取值范围为准
    **取值范围**：
    - true: 支持
    - false: 不支持
    **默认取值**：
    false: 不支持
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditRuleRisksNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditRuleRisksNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "offset": "value",
    "risk_levels": "value",
    "support_db_classify_rule": true
  }
}
```

```bash
hcloud DBSS ListAuditRuleRisksNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].id
    string    风险规则ID
  rules.[N].name
    string    风险规则名称
  rules.[N].type
    string    风险规则类型
    - LOGIN：登录 
    - OPERATE：操作
  rules.[N].feature
    string    风险规则特征
  rules.[N].status
    string    风险规则状态。
    - ON：开启
    - OFF：关闭
  rules.[N].rank
    integer    风险规则优先级。数字越小优先级越高。
  rules.[N].risk_level
    string    风险级别
    - LOW：低
    - MEDIUM：中
    - HIGH：高
    - NO_RISK：无风险
  rules.[N].rule_type
    string    规则类型
    - SYSTEM：系统 
    - CUSTOMIZE：自定义
  total
    integer    总数
  customize_total
    integer    自定义规则总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "feature": "CLIENT[Any]OPERATE[[SELECT]OBJECT[Any]",
      "id": "xX4W2ngBo47GiyUSBeOy",
      "name": "Database_drag_detection",
      "rank": -1,
      "risk_level": "HIGH",
      "status": "ON",
      "type": "OPERATE"
    },
    {
      "feature": "CLIENT[Any]OPERATE[[SELECT]OBJECT[Any]",
      "id": "xn4W2ngBo47GiyUSBeP4",
      "name": "Database_Slow_SQL_Detection",
      "rank": -2,
      "risk_level": "LOW",
      "status": "ON",
      "type": "OPERATE"
    }
  ],
  "total": 2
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
