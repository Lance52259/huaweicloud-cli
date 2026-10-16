# SetRiskOperationPolicy

编辑风险操作策略

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/audit/{{instance_id}}/rule/risk/{{id}}`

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
  --affect_rows
    required    integer    body    影响行数
  --affect_symbol
    required    string    body    影响行数操作符
    - GREATER：大于
    - EQUAL：等于
    - LESS：小于
    - GREATER_EQUAL：大于等于
    - LESS_EQUAL：小于等于
    - NO_MATCH：不等于
  --execution_symbol
    required    string    body    执行时长操作符
    - GREATER：大于
    - EQUAL：等于
    - LESS：小于
    - GREATER_EQUAL：大于等于
    - LESS_EQUAL：小于等于
    - NO_MATCH：不等于
  --execution_time
    required    integer    body    执行时长
  --risk_level
    required    string    body    风险等级  
    - LOW：低 
    - MEDIUM：中 
    - HIGH：高 
    - NO_RISK：无
  --rule_name
    required    string    body    规则名称
  --status
    required    string    body    状态 
    - OFF：已关闭 
    - ON：已开启
  --action
    optional    string    body    操作类型，多个用英文','分隔
  --client_ips
    optional    string    body    客户端IP，多个用英文','分隔
  --db_ids
    optional    string    body    数据库ID，多个用英文','分隔
  --exception_ips
    optional    string    body    例外IP，IP内不做匹配，多个用英文','分隔
  --ignore_case
    optional    boolean    body    是否忽略大小写
  --schemas.[N].column
    optional    string    body    目标字段
  --schemas.[N].schema
    optional    string    body    目标数据库
  --schemas.[N].table
    optional    string    body    目标表
```

## 请求示例

1. 执行 `hcloud DBSS SetRiskOperationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS SetRiskOperationPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "affect_rows": 1,
    "affect_symbol": "value",
    "client_ips": "value",
    "db_ids": "value",
    "exception_ips": "value",
    "execution_symbol": "value",
    "execution_time": 1,
    "ignore_case": true,
    "risk_level": "value",
    "rule_name": "value",
    "schemas": [
      {
        "column": "value",
        "schema": "value",
        "table": "value"
      }
    ],
    "status": "value"
  },
  "path": {
    "id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS SetRiskOperationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态 
    - SUCCESS：成功 
    - FAILED：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "SUCCESS"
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
