# ListJobs

查询指定课堂下的作业列表信息，支持分页查询。

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --source_from
    required    string    query    作业来源于课堂或课程。 取值范围： classroom:课堂作业 course:课程作业
  --source_id
    required    string    query    课堂ID或者课程ID。
  --limit
    optional    integer    query    每页包含的信息记录数
  --offset
    optional    integer    query    信息记录的起始编号
```

## 请求示例

1. 执行 `hcloud Classroom ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "source_from": "value",
    "source_id": "value"
  }
}
```

```bash
hcloud Classroom ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].name
    string    作业名称
  jobs.[N].job_id
    string    作业ID
  jobs.[N].is_send
    string    作业下发状态(unsend:作业未下发, send:作业已下发)
  jobs.[N].end_time
    string    作业截止时间, 日期格式：yyyy-MM-dd HH:mm:ss
  jobs.[N].average_score
    string    作业均分
  jobs.[N].submit_job_num
    integer    作业提交人数
  jobs.[N].create_status
    string    作业创建状态(yes:作业可以下发, no:作业不能下发)
  jobs.[N].send_type
    string    作业下发类型(specific:指定成员下发, all:下发课堂全员)
  jobs.[N].is_score_visibility
    string    作业成绩是否公布(unpublish:表示未公布成绩, publish:表示已公布成绩)
  jobs.[N].send_time
    string    作业下发时间, 日期格式：yyyy-MM-dd HH:mm:ss
  total
    integer    作业总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "average_score": "1.5",
      "create_status": "yes",
      "end_time": "2019-12-12 12:00:00",
      "is_score_visibility": "unpublish",
      "is_send": "send",
      "job_id": "0632910a5115448da1eb92202592fa24",
      "name": "作业",
      "send_time": "2019-12-12 12:00:00",
      "send_type": "all",
      "submit_job_num": 10
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
