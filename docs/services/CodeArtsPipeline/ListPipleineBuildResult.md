# ListPipleineBuildResult

获取项目下流水线执行状况

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/pipelines/build-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_date
    required    string    query    结束日期，起始日期和结束日期间隔不超过一个月，查询包含结束日期
  --limit
    required    integer    query    每次查询的条目数量
  --offset
    required    integer    query    偏移量,表示从此偏移量开始查询,offset大于等于0
  --project_id
    required    string    query    项目id
  --start_date
    required    string    query    起始日期,起始日期和结束日期间隔不超过一个月，查询包含起始日期
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPipleineBuildResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPipleineBuildResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_date": "value",
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "start_date": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPipleineBuildResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  build_results
    array    **参数解释**：
    执行状况数据列表。
    **取值范围**：
    不涉及。
  build_results.build_id
    string    **参数解释**：
    流水线执行ID。
    **取值范围**：
    不涉及。
  build_results.elapse_time
    string    **参数解释**：
    运行耗时，单位为毫秒。
    **取值范围**：
    不涉及。
  build_results.end_time
    string    **参数解释**：
    执行结束时间。
    **取值范围**：
    不涉及。
  build_results.outcome
    string    **参数解释**：
    运行结果。
    **取值范围**：
    - success：成功。
    - error：失败。
    - aborted：终止。
  build_results.pipeline_id
    string    **参数解释**：
    流水线id。
    **取值范围**：
    32位字符，由数字和字母组成。
  build_results.pipeline_name
    string    **参数解释**：
    流水线名称。
    **取值范围**：
    不涉及。
  build_results.start_time
    string    **参数解释**：
    执行开始时间。
    **取值范围**：
    不涉及。
  build_results.status
    string    **参数解释**：
    运行状态。
    **取值范围**：
    - waiting：等待中。
    - running：运行中。
    - verifying：待审核。
    - suspending：挂起。
    - completed：执行完成。
  limit
    integer    **参数解释**：
    每次查询的条目数量。
    **取值范围**：
    大于等于0。
  offset
    integer    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **取值范围**：
    offset大于等于0。
  total
    integer    **参数解释**：
    总条目数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_results": [
    {
      "build_id": "78",
      "elapse_time": "1542",
      "end_time": "2020-07-01 00:00:03",
      "outcome": "error",
      "pipeline_id": "414591be22c846e0a4d813ab874293dd",
      "pipeline_name": "pipeline-sdfsdfooo-copytesatest",
      "start_time": "2020-07-01 00:00:01",
      "status": "completed"
    },
    {
      "build_id": "1",
      "elapse_time": "1268",
      "end_time": "2020-07-01 10:07:53",
      "outcome": "success",
      "pipeline_id": "ccf64a1faf9c44d4bdd31a4eacf44f01",
      "pipeline_name": "pipeline-20200701100725",
      "start_time": "2020-07-01 10:07:51",
      "status": "suspending"
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 100
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
