# SetRiskOperationPolicy

编辑风险操作策略

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/audit/{{instance_id}}/rule/risk/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS SetRiskOperationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS SetRiskOperationPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "SELECT",
    "affect_rows": 10,
    "affect_symbol": "GREATER",
    "client_ips": "1.1.1.1",
    "db_ids": "ac2ed6dc2c6345af8ea9a53531b251b9in03",
    "exception_ips": "",
    "execution_symbol": "GREATER",
    "execution_time": 10,
    "ignore_case": true,
    "risk_level": "HIGH",
    "rule_name": "string",
    "schemas": [
      {
        "column": "testColumn",
        "schema": "testDB",
        "table": "testTable"
      }
    ],
    "status": "ON"
  },
  "path": {
    "id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS SetRiskOperationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
