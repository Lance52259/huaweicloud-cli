# UpdateAuditScopeRule

编辑审计范围规则

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/audit/{{instance_id}}/rule/scopes/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：
    审计范围ID。可通过查询审计范围策略列表接口ID字段获取。
    **约束限制**：
    不涉及
    **取值范围**：
    以查询审计范围策略列表接口值为准，字符长度16-64。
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
  --db_ids
    required    string    body    数据库ID，多个用英文逗号分隔，全部传[ALL]
  --db_names
    required    string    body    数据库名称，多个用英文逗号分隔，全部传[全部数据库]
  --rule_name
    required    string    body    名称
  --action
    optional    string    body    操作类型，多个用英文,分隔
  --db_users
    optional    string    body    数据库账号，多个用英文逗号分隔
  --exception_ips
    optional    string    body    例外IP，多个用英文逗号分隔
  --source_ips
    optional    string    body    源IP，多个用英文逗号分隔
  --source_ports
    optional    string    body    源端口，多个用英文逗号分隔
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS UpdateAuditScopeRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS UpdateAuditScopeRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
    "db_ids": "string",
    "db_names": "string",
    "db_users": "string",
    "exception_ips": "string",
    "rule_name": "string",
    "source_ips": "string",
    "source_ports": "string"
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
hcloud DBSS UpdateAuditScopeRule --cli-profile=profileName --cli-jsonInput=request.json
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
