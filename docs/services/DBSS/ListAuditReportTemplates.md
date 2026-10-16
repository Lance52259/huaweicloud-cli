# ListAuditReportTemplates

获取报表模板

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/{{instance_id}}/reports/templates`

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
hcloud DBSS ListAuditReportTemplates --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  os_type
    string    os类型
  templates.[N].template.db_ids
    string    数据库ID
  templates.[N].template.db_names
    string    数据库名称
  templates.[N].template.desc
    string    描述
  templates.[N].template.frequency
    string    周期
  templates.[N].template.group
    string    类型
    - COMPREHENSIVE：综合报表
    - COMPLIANCE：合规报表
    - DB_SPECIAL：数据库专项报表
    - CLIENT_SPECIAL：客户端专项报表
    - SQL_SPECIAL：SQL
  templates.[N].template.id
    string    模板ID
  templates.[N].template.name
    string    报表模板名称
  templates.[N].template.status
    string    状态
    - OFF：已关闭
    - ON：已开启
  templates.[N].template.type
    string    报表类型
    - COMPREHENSIVE：数据库安全综合报表
    - COMPLIANCE：数据库安全合规报表
    - SOX：SOX-萨班斯报表
    - PCI：行业标准安全报表
    - DB_ANALYSIS：数据库服务器分析报表
    - CLIENT_IP_ANALYSIS：客户端IP分析报表
    - SQL_DCL_COMMAND：DCL命令报表
    - SQL_DDL_COMMAND：DDL命令报表
    - SQL_DML_COMMAND：DML命令报表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "os_type": "amd64",
  "templates": [
    {
      "template": {
        "db_ids": "",
        "db_names": "",
        "desc": "数据库安全综合报表",
        "frequency": "AUDIT_REPORT_WEEK",
        "group": "COMPREHENSIVE",
        "id": "t8g7LJgBTpKZyZbbeTgS",
        "name": "数据库安全综合报表",
        "status": "ON",
        "type": "COMPREHENSIVE"
      }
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
