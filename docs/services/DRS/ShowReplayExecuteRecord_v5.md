# ShowReplayExecuteRecord

查询基于目标库执行时间的回放SQL统计

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/replay-execute-record`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --end_time
    required    integer    query    SQL执行记录的结束时间，格式为秒级时间戳。
  --start_time
    required    integer    query    SQL执行记录的起始时间，格式为秒级时间戳。
  --limit
    optional    integer    query    查询返回记录的数量限制，默认为10，最大值为2000。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录，默认为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ShowReplayExecuteRecord/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowReplayExecuteRecord/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ShowReplayExecuteRecord/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    列表中的项目总数，与分页无关。
  sql_records.[N].execute_time
    integer    执行记录的时间，格式为秒级时间戳。
  sql_records.[N].finished_sql
    integer    执行完的SQL数量。
  sql_records.[N].abnormal_sql
    integer    执行的异常SQL数量。
  sql_records.[N].slow_sql
    integer    执行的慢SQL数量。
  sql_records.[N].total_sql
    integer    执行记录的SQL总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_records": [
    {
      "abnormal_sql": 0,
      "execute_time": 1700439961,
      "finished_sql": 1,
      "slow_sql": 0,
      "total_sql": 1
    }
  ],
  "total_count": 1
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
