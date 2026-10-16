# ListTasks

获取任务中心的任务列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --end_time
    optional    string    query    结束时间。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100
  --name
    optional    string    query    任务名称。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --start_time
    optional    string    query    开始时间。
  --status
    optional    string    query    任务状态。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].instance_info.instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  tasks.[N].instance_info.instance_name
    string    实例名称。
  tasks.[N].instance_info.instance_status
    string    实例状态。
  tasks.[N].job_id
    string    任务ID。
  tasks.[N].name
    string    任务名称。
  tasks.[N].status
    string    任务状态。
  tasks.[N].process
    string    任务进度，单位：%。
  tasks.[N].created_at
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  tasks.[N].ended_at
    string    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  tasks.[N].fail_reason
    string    失败原因。
  total_count
    integer    任务数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "created_at": 1659344800845,
      "ended_at": 1659345296347,
      "fail_reason": 500000,
      "instance_info": {
        "instance_id": "ce2dce50f365430abe161bab79495a6ein14",
        "instance_name": "gauss-6568-zzh",
        "instance_status": "creating"
      },
      "job_id": "03bc055a-135c-4245-8bd8-b0bc6d3350b3",
      "name": "CreateGaussDBV5Instance",
      "process": "",
      "status": "Failed"
    },
    {
      "created_at": 1660198168706,
      "ended_at": 1660198535229,
      "fail_reason": null,
      "instance_info": {
        "instance_id": "20ba433bd7ee40da9cf35064f04f9e4cin14",
        "instance_name": "gauss-7875-lt-m",
        "instance_status": "deleted"
      },
      "job_id": "2cc16e0b-75ab-4a28-9453-16517e990bba",
      "name": "DeleteGaussDBV5Instance",
      "process": "",
      "status": "Completed"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
