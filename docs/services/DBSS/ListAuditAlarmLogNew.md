# ListAuditAlarmLogNew

查询审计告警信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/{{instance_id}}/alarm-log`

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
    required    integer    body    页码
  --size
    required    integer    body    每页条数
  --risk.[N]
    optional    array<string>    body    风险级别
    - LOW：低
    - MEDIUM：中
    - HIGH：高
  --status
    optional    string    body    告警确认状态
    - DONE：已确认
    - UNDO：未确认
  --time.end_time
    optional    string    body    结束时间，必须和start_time成对出现。格式必须为yyyy-MM-dd HH:mm:ss。UTC时间
  --time.start_time
    optional    string    body    开始时间，必须和end_time成对出现。格式必须为yyyy-MM-dd HH:mm:ss。UTC时间
  --time.time_range
    optional    string    body    时间范围。和start_time，end_time不能同时使用，同时传该参数优先级更高。枚举值
    - HALF_HOUR：半小时
    - HOUR：1小时
    - THREE_HOUR：3小时
    - TWELVE_HOUR：12小时
    - DAY：1天
    - WEEK：1周
    - MONTH：1个月;
  --type
    optional    string    body    告警类型
    - RISK_RULE：风险规则
    - RISK_CPU：CPU超限
    - RISK_MEMORY：内存超限
    - RISK_DISK：磁盘超限
    - RISK_DISK_CAPACITY：磁盘容量不足六个月
    - RISK_BACKUP：备份失败
    - AUDIT_QPS_OVERFLOW：流量超限入库延迟告警
    - RISK_AGENT：Agent异常
    - AUDIT_BACKUP_FAILED：实例备份失败(运维侧)
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditAlarmLogNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditAlarmLogNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "page": 1,
    "risk": [
      {}
    ],
    "size": 1,
    "status": "value",
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    },
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS ListAuditAlarmLogNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总条数
  alarm_log.[N].id
    string    告警ID
  alarm_log.[N].alarm_life
    string    告警状态
    - ON：持续中
    - OFF：已关闭
  alarm_log.[N].send_email
    boolean    是否发送邮件
  alarm_log.[N].alarm_time
    string    告警发生时间
  alarm_log.[N].alarm_type
    string    告警类型
    - RISK_RULE：风险规则
    - RISK_CPU：CPU超限
    - RISK_MEMORY：内存超限
    - RISK_DISK：磁盘超限
    - RISK_DISK_CAPACITY：磁盘容量不足六个月
    - RISK_BACKUP：备份失败
    - AUDIT_QPS_OVERFLOW：流量超限入库延迟告警
    - RISK_AGENT：Agent异常
    - AUDIT_BACKUP_FAILED：实例备份失败(运维侧)
  alarm_log.[N].alarm_fix_time
    string    告警恢复时间
  alarm_log.[N].alarm_status
    string    告警确认状态
    - DONE：已确认
    - UNDO：未确认
  alarm_log.[N].alarm_risk
    string    告警风险等级
    - LOW：低
    - MEDIUM：中
    - HIGH：高
  alarm_log.[N].alarm_description
    string    告警描述信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_log": [
    {
      "alarm_description": "DISK USAGE 5%",
      "alarm_fix_time": null,
      "alarm_life": "ON",
      "alarm_risk": "HIGH",
      "alarm_status": "UNDO",
      "alarm_time": "2024-04-25 06:55:00",
      "alarm_type": "RISK_DISK",
      "id": "99AJFI8BZEbGVdGbOczC",
      "send_email": true
    },
    {
      "alarm_description": "MEMORY USAGE 53.54%",
      "alarm_fix_time": null,
      "alarm_life": "ON",
      "alarm_risk": "HIGH",
      "alarm_status": "UNDO",
      "alarm_time": "2024-04-25 06:55:00",
      "alarm_type": "RISK_MEMORY",
      "id": "9tAJFI8BZEbGVdGbOcy4",
      "send_email": true
    },
    {
      "alarm_description": "CPU USAGE 1.0%",
      "alarm_fix_time": null,
      "alarm_life": "ON",
      "alarm_risk": "HIGH",
      "alarm_status": "UNDO",
      "alarm_time": "2024-04-25 06:55:00",
      "alarm_type": "RISK_CPU",
      "id": "9dAJFI8BZEbGVdGbOcyq",
      "send_email": true
    }
  ],
  "total_num": 3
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
