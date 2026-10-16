# ListUserDrugJob

获取用户所属空间的药物作业列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/drug-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_end_time
    optional    integer    query    最大创建时间。
  --create_start_time
    optional    integer    query    最小创建时间。
  --eihealth_project_names
    optional    array<string>    query    空间名称列表，多个值之间使用逗号分隔。
  --finish_end_time
    optional    integer    query    最大结束时间。
  --finish_start_time
    optional    integer    query    最小结束时间。
  --is_creator
    optional    boolean    query    是否仅展示本人创建资源。
  --job_name
    optional    string    query    作业名称。
  --labels
    optional    array<string>    query    标签列表。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
  --sort_dir
    optional    string    query    排序规则，目前默认时间降序。
  --sort_key
    optional    string    query    排序规则，目前默认时间降序，支持根据create_time|finish_time|running_time|total_time排序。
  --status_list
    optional    array<string>    query    作业运行状态列表，支持WAITING|RUNNING|FINISHED|FAILED|CANCELLED。
  --types
    optional    array<string>    query    作业类型列表，支持DOCKING|OPTIMIZATION|ADMET|POC_MOL_DESIGN|SEARCH|GENERATION|CPI|FEP|POCKET_DETECTION|TARGET_OPT|CLUSTERING。
```

## 请求示例

1. 执行 `hcloud eiHealth ListUserDrugJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListUserDrugJob/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_end_time": 1,
    "create_start_time": 1,
    "eihealth_project_names": [
      "value1"
    ],
    "finish_end_time": 1,
    "finish_start_time": 1,
    "is_creator": true,
    "job_name": "value",
    "labels": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status_list": [
      "value1"
    ],
    "types": [
      "value1"
    ]
  }
}
```

```bash
hcloud eiHealth ListUserDrugJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    作业id
  jobs.[N].name
    string    作业的名称，取值范围：[1,63]，允许大小写字母、数字、以及特殊字符中划线(-)
  jobs.[N].eihealth_project_id
    string    **参数解释**：
    作业所属空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-63]个字符，允许大小写字母、数字、以及特殊字符中划线（-）。
    **默认取值**：
    不涉及
  jobs.[N].eihealth_project_name
    string    **参数解释**：
    作业所属空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  jobs.[N].upstream_job_info
    string    **参数解释**：
    上游作业信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  jobs.[N].labels.[N]
    array<string>    作业标签
  jobs.[N].status
    string    作业状态
  jobs.[N].type
    string    作业类型
  jobs.[N].create_time
    string    作业创建时间
  jobs.[N].finish_time
    string    作业结束时间
  jobs.[N].start_time
    string    作业开始时间
  jobs.[N].failed_message
    string    失败提示，当作业执行失败时会返回
  jobs.[N].user_name
    string    创建任务的用户名称
  jobs.[N].output_dir
    string    作业结果输出目录
  jobs.[N].expect_charge_num
    number    预估功能调用消耗次数
  jobs.[N].real_charge_num
    number    实际功能调用消耗次数
  jobs.[N].progress.overall
    number    整体进度
  jobs.[N].progress.estimated_finish_time
    integer    预计结束时间，毫秒
  count
    integer    作业总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "jobs": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "eihealth_project_id": "d57g37ee-831d-4f64-afca-e2fd05f0824d",
      "eihealth_project_name": "demo-project",
      "expect_charge_num": 1,
      "failed_message": "null",
      "finish_time": "2021-01-30T02:53:26Z",
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "labels": [
        "labelA",
        "labelB"
      ],
      "name": "demo-job",
      "output_dir": "job-analysis/job-name",
      "real_charge_num": 1,
      "start_time": "2021-01-30T02:34:37Z",
      "status": "FINISHED",
      "type": "OPTIMIZATION",
      "user_name": "demo-user-name"
    }
  ],
  "running_count": 0,
  "waiting_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
