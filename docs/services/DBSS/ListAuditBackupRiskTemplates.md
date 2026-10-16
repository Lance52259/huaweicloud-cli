# ListAuditBackupRiskTemplates

获取风险导出配置列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/{{instance_id}}/backup/risk/templates`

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
```

## 请求示例

```bash
hcloud DBSS ListAuditBackupRiskTemplates --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].db_id
    string    数据库ID
  templates.[N].db_ip
    string    数据库IP
  templates.[N].db_name
    string    数据库名称
  templates.[N].db_port
    integer    数据库端口
  templates.[N].id
    string    配置ID
  templates.[N].status
    integer    状态
    - 0：关闭
    - 1：开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "db_id": "twS8v5gBhN3UjKKcoyJ6",
      "db_ip": "10.0.2.3",
      "db_name": "pgtest",
      "db_port": 5300,
      "id": null,
      "status": 0
    },
    {
      "db_id": "UAQ2xZgBhN3UjKKchSay",
      "db_ip": "192.168.1.62",
      "db_name": "rds-chen2025",
      "db_port": 5432,
      "id": null,
      "status": 0
    },
    {
      "db_id": "4YF4Y5gBzqyXNYgsjgsC",
      "db_ip": "122.24.4.52",
      "db_name": "testmu",
      "db_port": 1,
      "id": null,
      "status": 0
    }
  ]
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
