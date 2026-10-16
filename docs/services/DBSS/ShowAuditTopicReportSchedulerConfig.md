# ShowAuditTopicReportSchedulerConfig

获取报表的计划任务配置信息（topic方式）

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/{{instance_id}}/reports/tasks/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：
    模板ID。可通过获取报表模板接口ID字段获取。
    **约束限制**：
    不涉及
    **取值范围**：
    以获取报表模板接口值为准，字符长度16-64。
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
hcloud DBSS ShowAuditTopicReportSchedulerConfig --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scheduler.db_ids
    string    数据库ID
  scheduler.format
    string    文件类型
  scheduler.frequency
    string    周期
    - AUDIT_REPORT_DAY：天
    - AUDIT_REPORT_WEEK：周
    - AUDIT_REPORT_MONTH：月
    - AUDIT_REPORT_YEAR：年
    - AUDIT_REPORT_REAL_TIME：实时
  scheduler.id
    string    报表模板ID
  scheduler.mode
    string    调度方式
  scheduler.notice
    string    是否通知 
    - OFF：不通知 
    - ON：通知
  scheduler.start_time
    string    开始时间
  scheduler.status
    string    模板状态
    - ON：开启
    - OFF：关闭
  scheduler.topic_urn
    string    主题URN
  smn_effective
    boolean    是否支持订阅 
    - true：支持 
    - false：不支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scheduler": null,
  "smn_effective": true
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
