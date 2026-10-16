# ListEmailRecord

查询邮件推送记录

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/batch-inspection/email-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_type
    required    string    query    数据库类型。支持MySQL、TaurusDB、GaussDB、MariaDB。
  --end_at
    optional    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --limit
    optional    integer    query    每页记录数
  --offset
    optional    integer    query    偏移量
  --send_status
    optional    integer    query    发送状态
  --start_at
    optional    integer    query    开始时间（Unix timestamp），单位：毫秒。
```

## 请求示例

1. 执行 `hcloud DAS ListEmailRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListEmailRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "offset": 1,
    "send_status": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListEmailRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  email_record_list.[N].send_at
    integer    发送时间（Unix timestamp），单位：毫秒。
  email_record_list.[N].send_status
    integer    发送状态
  email_record_list.[N].email
    string    邮箱地址
  email_record_list.[N].topic
    string    主题名称
  email_record_list.[N].topic_urn
    string    主题标识符
  email_record_list.[N].instance_health_report_list.[N].task_id
    string    报告ID
  email_record_list.[N].instance_health_report_list.[N].instance_id
    string    实例ID
  email_record_list.[N].instance_health_report_list.[N].instance_name
    string    实例名称
  email_record_list.[N].instance_health_report_list.[N].start_at
    integer    诊断起始时间（Unix timestamp），单位：毫秒。
  email_record_list.[N].instance_health_report_list.[N].end_at
    integer    诊断终止时间（Unix timestamp），单位：毫秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "email_record_list": [
    {
      "email": "test@example.com",
      "instance_health_report_list": [
        {
          "end_at": 0,
          "instance_id": "string",
          "instance_name": "string",
          "start_at": 0,
          "task_id": "string"
        }
      ],
      "send_at": 0,
      "send_status": 0,
      "topic": "test_topic",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
