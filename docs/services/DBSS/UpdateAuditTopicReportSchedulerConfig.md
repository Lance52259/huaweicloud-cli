# UpdateAuditTopicReportSchedulerConfig

更改报表的计划任务配置信息（topic方式）

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/{{instance_id}}/reports/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --scheduler.format
    required    string    body    文件类型,默认ZIP
  --scheduler.frequency
    required    string    body    周期
  --scheduler.id
    required    string    body    模板ID
  --scheduler.mode
    required    string    body    调度方式
  --scheduler.notice
    required    string    body    是否通知 
    - OFF：不通知 
    - ON：通知
  --scheduler.start_time
    required    string    body    开始时间
  --scheduler.status
    required    string    body    模板状态
  --scheduler.topic_urn
    required    string    body    主题URN
  --scheduler.db_ids
    optional    string    body    数据库ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS UpdateAuditTopicReportSchedulerConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS UpdateAuditTopicReportSchedulerConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "scheduler": {
      "db_ids": "ytjeZgBBt8O6JSxIFIq",
      "format": "ZIP",
      "frequency": "string",
      "id": "string",
      "mode": "string",
      "notice": "string",
      "start_time": "string",
      "status": "string",
      "topic_urn": "string"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS UpdateAuditTopicReportSchedulerConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态 
    - success：成功 
    - fail：失败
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
