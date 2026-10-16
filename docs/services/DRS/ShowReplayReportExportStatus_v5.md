# ShowReplayReportExportStatus

查询流量回放任务的报告文件导出状态

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/sql-export-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --file_type
    required    string    query    导出的sql文件类型。取值范围：
    - abnormal_sql ：异常sql列表
    - abnormal_sql_detail ：异常sql详情
    - slow_sql ：慢sql列表
    - slow_sql_detail ： 慢sql详情
```

## 请求示例

```bash
hcloud DRS ShowReplayReportExportStatus/v5 --cli-profile=profileName --project_id=value --job_id=value --file_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  export_status
    string    导出状态。取值范围：
    - EXPORTING ：导出中
    - EXPORT_COMPLETE ：导出完成
    - EXPORT_COMMON_FAILED ：导出失败
  job_id
    string    任务id
  file_type
    string    导出的sql文件类型。取值范围：
    - abnormal_sql ：异常sql列表
    - error_sql_detail ：异常sql详情
    - slow_sql ：慢sql列表
    - slow_sql_detail ： 慢sql详情
  failed_reason
    string    失败原因
  total_count
    integer    导出的数据总量
  current_count
    integer    当前已经处理数据量
  progress_percentage
    integer    任务进度百分数
  uploaded_file_names.[N]
    array<string>    已经上传到obs的文件名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_count": 44,
  "export_status": "EXPORT_COMPLETE",
  "file_type": "abnormal_sql",
  "job_id": "70e22c43-79e0-426a-8c97-0054efdjb60a",
  "progress_percentage": 100,
  "reason": "",
  "total_count": 44,
  "uploaded_file_names": [
    "70e22c43-79e0-426a-8c97-0054efdjb60a_abnormalSql_1.zip"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10020000",
  "error_msg": "Incorrect parameter type."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
