# SwitchAuditDatabaseNew

开启关闭数据库

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/audit/{{instance_id}}/databases/switch`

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
  --id
    required    string    body    数据库ID,可在查询数据库列表接口的ID字段获取。
  --status
    required    string    body    开关状态
    - ON：开启
    - OFF：关闭
  --lts_audit_switch
    optional    integer    body    是否关闭LTS审计,DWS数据库场景使用。若用户未选择关闭LTS审计,则不做操作。
    - 1：是
    - 0 或 其它：保持原状
```

## 请求示例

1. 执行 `hcloud DBSS SwitchAuditDatabaseNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS SwitchAuditDatabaseNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": "value",
    "lts_audit_switch": 1,
    "status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS SwitchAuditDatabaseNew --cli-profile=profileName --cli-jsonInput=request.json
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
  "status": "success"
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
