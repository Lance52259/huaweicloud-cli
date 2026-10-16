# ListAssessTask

分页查询评估任务列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/assess-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    每页显示的条目数量
  --offset
    required    integer    query    分页参数
  --application_id
    optional    string    query    应用id
  --assess_status_list
    optional    array<string>    query    评估任务状态
```

## 请求示例

1. 执行 `hcloud COC ListAssessTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListAssessTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "application_id": "value",
    "assess_status_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud COC ListAssessTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    总任务数
  data.result.[N].id
    string    唯一标识ID
  data.result.[N].application_name
    string    应用名称
  data.result.[N].application_id
    string    应用ID
  data.result.[N].status
    string    评估任务状态. 
    no_assessment 未评估
    assess_finish 评估完成
    assess_failed 评估失败
    assessing     评估中
  data.result.[N].reason
    string    失败原因
  data.result.[N].progress
    integer    评估进度
  data.result.[N].score
    number    -
  data.result.[N].assess_report_id
    string    评估报告编号ID
  data.result.[N].create_time
    integer    创建时间
  data.result.[N].last_assess_time
    integer    最新评估时间
  data.result.[N].last_update_time
    integer    最新更新时间
  data.result.[N].creator
    string    创建人ID
  data.result.[N].creator_name
    string    创建人名称
  data.result.[N].operator
    string    操作人ID
  data.result.[N].operator_name
    string    操作人名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "result": [
      {
        "application_id": "649aac904e1324552ce31111",
        "application_name": "COC-CDR",
        "assess_report_id": "ASR202411051051453511e385b1babb047658266007480ed41ce",
        "create_time": 0,
        "creator": "a293d277b3ff46db8af067eec48f1111",
        "creator_name": "COC-CDR",
        "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
        "last_assess_time": 0,
        "last_update_time": 0,
        "operator": "a293d277b3ff46db8af067eec48f1111",
        "operator_name": "COC-CDR",
        "progress": 100,
        "reason": "No resource exists in the application.",
        "score": 68.89,
        "status": "no_assessment"
      }
    ],
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
