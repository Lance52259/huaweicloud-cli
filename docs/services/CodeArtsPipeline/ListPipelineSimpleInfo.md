# ListPipelineSimpleInfo

获取流水线列表接口

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v3/pipelines/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --creator_ids
    optional    string    body    **参数解释**：
    创建人id，有多个值时用逗号分隔，id个数取值[0,10]，非必选
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --executor_ids
    optional    string    body    **参数解释**：
    执行人id。有多个值时用逗号分隔，id个数取值[0,10]，非必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --git_url
    optional    string    body    **参数解释**：
    代码仓地址。仅支持codehub仓库，如：git@codehub.XXX.git
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    body    **参数解释**：
    每次查询的条目数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    取值[10-50]。
    **默认取值**：
    10。
  --offset
    optional    integer    body    **参数解释**：
    偏移量。表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    offset大于等于0。
    **默认取值**：
    不涉及。
  --outcome
    optional    string    body    **参数解释**：
    流水线执行结果。
    **约束限制**：
    不涉及。
    **取值范围**：
    - success：成功。
    - error：失败。
    - aborted：终止。
    **默认取值**：
    不涉及。
  --pipeline_name
    optional    string    body    **参数解释**：
    流水线名字。查询时进行模糊匹配。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --project_ids
    optional    string    body    **参数解释**：
    项目id，有多个值时用逗号分隔，id个数取值[0,10]，非必选。如果该参数有值，则获取对应项目下的流水线列表；如果没有值，则获取用户有权限的所有项目的流水线列表
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sort_dir
    optional    string    body    **参数解释**：
    排序方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - asc：按排序字段升序。
    - desc：按排序字段降序。
    **默认取值**：
    不涉及。
  --sort_key
    optional    string    body    **参数解释**：
    用于排序的字段，非必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --status
    optional    string    body    **参数解释**：
    流水线运行状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - waiting：等待中。
    - running：运行中。
    - verifying：待审核。
    - suspending：挂起。
    - completed：执行完成。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPipelineSimpleInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPipelineSimpleInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "creator_ids": "value",
    "executor_ids": "value",
    "git_url": "value",
    "limit": 1,
    "offset": 1,
    "outcome": "value",
    "pipeline_name": "value",
    "project_ids": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPipelineSimpleInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    **参数解释**：
    每次查询的条目数量。
    **取值范围**：
    大于等于0。
  offset
    integer    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **取值范围**：
    大于等于0。
  result
    array    **参数解释**：
    流水线列表。
    **取值范围**：
    不涉及。
  result.create_time
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  result.creator_id
    string    **参数解释**：
    流水线创建人id。
    **取值范围**：
    32位字符，由数字和字母组成。
  result.creator_name
    string    **参数解释**：
    流水线创建人名字。
    **取值范围**：
    不涉及。
  result.executor_id
    string    **参数解释**：
    流水线执行人id。
    **取值范围**：
    32位字符，由数字和字母组成。
  result.executor_name
    string    **参数解释**：
    流水线执行人名字。
    **取值范围**：
    不涉及。
  result.pipeline_id
    string    **参数解释**：
    流水线id。
    **取值范围**：
    32位字符，由数字和字母组成。
  result.pipeline_name
    string    **参数解释**：
    流水线名称。
    **取值范围**：
    不涉及。
  result.project_id
    string    **参数解释**：
    项目id。
    **取值范围**：
    32位字符，由数字和字母组成。
  result.project_name
    string    **参数解释**：
    项目名称。
    **取值范围**：
    不涉及。
  result.start_time
    string    **参数解释**：
    启动时间。
    **取值范围**：
    不涉及。
  result.watched
    string    **参数解释**：
    用户是否关注流水线。
    **取值范围**：
    - true：关注流水线。
    - false：未关注流水线。
  total
    integer    **参数解释**：
    总条目数量。
    **取值范围**：
    大于等于0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "offset": 0,
  "result": [
    {
      "create_time": "2020-10-15 17:12:11",
      "creator_id": "XXX",
      "creator_name": "XXX",
      "executor_id": "XXX",
      "executor_name": "XXX",
      "pipeline_id": "XXX",
      "pipeline_name": "XXX",
      "project_id": "XXX",
      "project_name": "XXX",
      "start_time": "2020-10-16 10:28:16",
      "watched": "true"
    },
    {
      "create_time": "2020-10-15 14:08:11",
      "creator_id": "XXX",
      "creator_name": "XXX",
      "executor_id": "XXX",
      "executor_name": "XXX",
      "pipeline_id": "XXX",
      "pipeline_name": "XXX",
      "project_id": "XXX",
      "project_name": "XXX",
      "start_time": "2020-10-15 15:02:30",
      "watched": "false"
    }
  ],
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
