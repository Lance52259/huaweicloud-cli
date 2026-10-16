# ExportReplayReport

导出流量回放任务SQL报告文件

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/export-replay-sql`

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
    required    string    body    导出的sql文件类型。取值范围：
    - abnormal_sql ：异常sql列表
    - abnormal_sql_detail ：异常sql详情
    - slow_sql ：慢sql列表
    - slow_sql_detail ： 慢sql详情
    - sql_result_inconsistent：目标库和镜像库执行结果不一致的sql详情
  --end_time
    optional    string    body    结束时间
  --field_names.[N]
    optional    array<string>    body    导出的字段名。file_type为时为error_sql_detail、slow_sql_detail必填。取值范围：
    -id ：自增ID
    -gmtCreate ：创建时间
    -gmtModified ：修改时间
    -shardId ：分片ID
    -startTimestamp ：源库SQL开始执行时间戳
    -executeTimePartition ：回放时间分区
    -schemaName ：库名
    -queryType ：SQL类型
    -sqlStatement ：SQL内容
    -sqlTemplate ：SQL模板
    -errorInfo ：异常信息
    -targetType ：目标库类型
  --start_time
    optional    string    body    开始时间
```

## 请求示例

1. 执行 `hcloud DRS ExportReplayReport/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ExportReplayReport/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "field_names": [
      {}
    ],
    "file_type": "value",
    "start_time": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ExportReplayReport/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000023",
  "error_msg": "program exception"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
