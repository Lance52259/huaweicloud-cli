# ListAuditReports

查询报表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/{{instance_id}}/reports/list`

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
  --page
    required    integer    body    当前页码
  --size
    required    integer    body    每页条数
  --name
    optional    string    body    报表名称
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditReports --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "page": 1,
    "size": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS ListAuditReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  reports.[N].report.db_ids
    string    数据库ID
  reports.[N].report.db_names
    string    数据库名称
  reports.[N].report.end_time
    string    结束时间
  reports.[N].report.finish_time
    string    完成时间
  reports.[N].report.format
    string    格式 
    - pdf：PDF文件 
    - zip：zip文件
  reports.[N].report.id
    string    报表ID
  reports.[N].report.name
    string    报表名称
  reports.[N].report.percentum
    integer    进度
  reports.[N].report.start_time
    string    开始时间
  reports.[N].report.template_type
    string    报表类型
    - PDF：pdf
    - ZIP：zip
  reports.[N].report.type
    string    周期
    - AUDIT_REPORT_DAY：按天
    - AUDIT_REPORT_WEEK：按周
    - AUDIT_REPORT_MONTH：按月
    - AUDIT_REPORT_YEAR：按年
    - AUDIT_REPORT_REAL_TIME：立即
  reports.[N].report.url
    string    地址URL
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "reports": [
    {
      "report": {
        "db_ids": "",
        "db_names": "",
        "end_time": "2025-08-21 07:03:31",
        "finish_time": "2025-08-21 07:03:56",
        "format": "pdf",
        "id": "ocdwy5gBPj4d6CRt90sh",
        "name": "数据库安全综合报表",
        "percentum": 100,
        "start_time": "2025-08-20 16:00:00",
        "template_type": "COMPREHENSIVE",
        "type": "AUDIT_REPORT_REAL_TIME",
        "url": "/results/ocdwy5gBPj4d6CRt90sh/download-report"
      }
    }
  ],
  "total": 1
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
