# ListAsyncJobs

查询租户批量异步创建的任务列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/batch-async-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --async_job_id
    optional    string    query    **参数解释**：
    
    批量异步创建的任务ID，用于按任务ID筛选查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --domain_name
    optional    string    query    **参数解释**：
    
    批量异步创建任务的租户名，用于按租户名筛选查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    
    查询返回记录的数量限制，用于分页查询时控制每页返回的数据条数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --offset
    optional    integer    query    **参数解释**：
    
    偏移量，表示查询该偏移量后面的记录，用于分页查询。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    0
  --sort_dir
    optional    string    query    **参数解释**：
    
    排序方向，指定返回结果按升序或降序排列。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - desc：降序
    - asc：升序
    
    **默认取值**：
    
    desc
  --sort_key
    optional    string    query    **参数解释**：
    
    返回结果按该关键字排序，指定批量异步任务列表的排序依据。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - create_time：按创建时间排序
    
    **默认取值**：
    
    create_time
  --status
    optional    string    query    **参数解释**：
    
    批量异步创建的任务状态，用于按任务状态筛选查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ASYNC_JOB_VALIDATING：批量异步任务参数校验中
    - ASYNC_JOB_VALIDATE_FAILED：批量异步任务参数校验失败
    - AUTO_PARAM_VALIDATE_SUCCESS：批量异步任务参数校验成功
    - COMMIT_SUCCESS：批量异步任务提交成功
    
    **默认取值**：
    
    不涉及
  --user_name
    optional    string    query    **参数解释**：
    
    批量异步创建任务的用户名，用于按用户名筛选查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS ListAsyncJobs/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListAsyncJobs/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "async_job_id": "value",
    "domain_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud DRS ListAsyncJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    
    列表中的项目总数，与分页无关。表示满足查询条件的记录总数量，用于分页计算。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].async_job_id
    string    **参数解释**：
    
    批量异步创建的任务ID，唯一标识一个批量异步创建任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].status
    string    **参数解释**：
    
    批量异步创建的任务状态，表示异步任务的当前执行阶段。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ASYNC_JOB_VALIDATING：批量异步任务参数校验中
    - ASYNC_JOB_VALIDATE_FAILED：批量异步任务参数校验失败
    - AUTO_PARAM_VALIDATE_SUCCESS：批量异步任务参数校验成功
    - COMMIT_SUCCESS：批量异步任务提交成功
    
    **默认取值**：
    
    不涉及
  jobs.[N].domain_name
    string    **参数解释**：
    
    批量异步创建任务的租户名，标识创建该任务所属的租户（域名）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].user_name
    string    **参数解释**：
    
    批量异步创建任务的用户名，标识创建该任务的具体IAM用户。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].create_time
    string    **参数解释**：
    
    批量异步创建任务的创建时间，表示任务首次被创建的时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "async_job_id": "bd4193aa-072d-4ce6-beec-adffc7252341",
      "create_time": "2022-11-07T06:41:08Z",
      "domain_name": "domain_name1",
      "status": "ASYNC_JOB_CREATING",
      "user_name": "user_name1"
    },
    {
      "async_job_id": "7b65d750-51e5-4647-a088-663d28152a3d",
      "create_time": "2022-11-05T16:03:45Z",
      "domain_name": "domain_name2",
      "status": "ASYNC_JOB_COMPLETED",
      "user_name": "user_name2"
    }
  ],
  "total_count": 2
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
