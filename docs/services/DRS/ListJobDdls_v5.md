# ListJobDdls

查询增量DDL列表，可根据status查询

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/ddl`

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
  --end_seq_no
    optional    integer    query    DDL序列结束值。
  --limit
    optional    integer    query    查询返回记录的数量限制.默认值为10。
  --offset
    optional    integer    query    偏移量，默认值为0，表示查询该偏移量后面的记录。
  --start_seq_no
    optional    integer    query    DDL序列起始值。
  --status
    optional    integer    query    DDL状态，0为无告警，1为告警中。
```

## 请求示例

1. 执行 `hcloud DRS ListJobDdls/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListJobDdls/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_seq_no": 1,
    "limit": 1,
    "offset": 1,
    "start_seq_no": 1,
    "status": 1
  }
}
```

```bash
hcloud DRS ListJobDdls/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ddl_list.[N].seqno
    integer    记录唯一序号。
  ddl_list.[N].checkpoint
    string    数据源库位点。
  ddl_list.[N].status
    integer    DDL告警状态。0无告警，1告警中。
  ddl_list.[N].ddl_timestamp
    integer    DDL在源库执行时间。
  ddl_list.[N].ddl_text
    string    DDL内容。
  ddl_list.[N].exe_result
    boolean    DDL执行结果。false执行失败，true执行成功。
  ddl_list.[N].record_time
    integer    数据记录时间。
  ddl_list.[N].clean_time
    integer    DDL告警清理时间。
  count
    integer    列表中的项目总数，与分页无关。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "ddl_list": [
    {
      "checkpoint": "mysql-bin.000006:431;200e3d00-4a57-11ef-8a76-fa163ef2208a:7;200e3d00-4a57-11ef-8a76-fa163ef2208a:1-7",
      "clean_time": 1721897321317,
      "ddl_text": "/* sql from das */ALTER TABLE `test1`.`test1`\n\tADD COLUMN `sex` VARCHAR(32) NULL AFTER `name`",
      "ddl_timestamp": 1721894317000,
      "exe_result": true,
      "record_time": 1721894318544,
      "seqno": 30,
      "status": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
