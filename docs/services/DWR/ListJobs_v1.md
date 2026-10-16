# ListJobs

根据指定条件查询列举任务的详情。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/jobs/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    optional    string    query    **参数解释：**
    查询结束时间。
    **约束限制：**
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  --limit
    optional    string    query    **参数解释：**
    查询记录数。
    **约束限制：**
    不能为负数。
    **取值范围：**
    [1-100]。
    **默认取值:**
    1。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制：**
    必须为数字，不能为负数。
    **取值范围：**
    [0-4096]
    **默认取值:**
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --start_time
    optional    string    query    **参数解释：**
    查询开始时间。
    **约束限制：**
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  --status
    optional    string    query    **参数解释：**
    任务状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    1、“Running”：执行中；
    2、“Completed”：完成；
    3、“Failed”：失败。
    **默认取值:**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWR ListJobs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR ListJobs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": "value",
    "limit": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud DWR ListJobs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释：**
    返回码。参见错误码章节。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  message
    string    **参数解释：**
    描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.jobs.[N].job_id
    string    **参数解释：**
    创建知识仓实例的任务id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.jobs.[N].status
    string    **参数解释：**
    任务执行状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    Running：任务正在执行
    Completed：任务执行成功
    Failed：任务执行失败
    **默认取值:**
    不涉及。
  data.jobs.[N].name
    string    **参数解释：**
    任务名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.jobs.[N].create_time
    string    **参数解释：**
    创建时间。
    **约束限制：**
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.jobs.[N].end_time
    string    **参数解释：**
    结束时间。
    **约束限制：**
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.jobs.[N].progress
    string    **参数解释：**
    任务执行进度。运行中状态返回执行进度，例如“60%”，表示任务执行进度为60%。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1%-100%]。
    **默认取值:**
    不涉及。
  data.jobs.[N].store_name
    string    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  data.jobs.[N].fail_reason
    string    **参数解释：**
    任务执行失败时的错误信息。
    **约束限制：**
    当status是Failed时生效。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "LMS.00000000",
  "data": {
    "jobs": [
      {
        "create_time": "2025-07-16T09:21:44Z",
        "end_time": "2025-07-16T09:21:45Z",
        "job_id": "8234ba08-74ca-4a23-b129-460f73537dfe",
        "name": "CREATE_INSTANCE_JOB",
        "progress": "100%",
        "status": "Completed",
        "store_name": "test-storename"
      }
    ]
  },
  "message": "list jobs success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
