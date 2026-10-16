# ShowListHistory

查看构建任务的构建历史列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --interval
    required    integer    query    距今天的时间区间（单位：天），interval小于等于30
  --limit
    required    integer    query    每页显示的条目数量，limit小于等于100
  --offset
    required    integer    query    分页页码， 表示从此页开始查询， offset大于等于0
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ShowListHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ShowListHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value"
  },
  "query": {
    "interval": 1,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsBuild ShowListHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  history_records.[N].record_id
    string    构建记录id--唯一key
  history_records.[N].job_id
    string    任务id
  history_records.[N].build_number
    integer    构建编号
  history_records.[N].start_time
    string    构建开始时间
  history_records.[N].end_time
    string    构建结束时间
  history_records.[N].result
    string    构建结果
  total
    integer    记录总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history_records": [
    {
      "build_number": 55,
      "end_time": "2020-12-30T17:33:27+08:00",
      "job_id": "f9d6c8466d614a9788e9a0acf6c15f46",
      "record_id": "20201230.1",
      "result": "FAILURE",
      "start_time": "2020-12-30T17:33:11+08:00"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
