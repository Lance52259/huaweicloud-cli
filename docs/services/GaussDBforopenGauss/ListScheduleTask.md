# ListScheduleTask

查看定时任务列表

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/schedule-tasks`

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
    optional    string    query    结束时间，格式为yyyy-mm-ddThh:mm:ssZ。
  --instance_id
    optional    string    query    实例id。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100
  --name
    optional    string    query    任务名称。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --start_time
    optional    string    query    开始时间，格式为yyyy-mm-ddThh:mm:ssZ。
  --status
    optional    string    query    任务状态。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListScheduleTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListScheduleTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_id
    string    任务ID。
  tasks.[N].task_name
    string    任务名称。
  tasks.[N].status
    string    任务状态。
  tasks.[N].create_time
    string    任务创建时间,格式为yyyy-mm-ddThh:mm:ssZ。
  tasks.[N].start_time
    string    任务开始时间,格式为yyyy-mm-ddThh:mm:ssZ。
  tasks.[N].instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  tasks.[N].instance_name
    string    实例名称。
  tasks.[N].task_content
    string    任务信息。
  total_count
    integer    任务数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "create_time": "2024-11-16T01:47:20+0800",
      "instance_id": "881208cd129e40e0ae587841e7c6ace1in14",
      "instance_name": "gauss-3c7d",
      "start_time": "2024-11-17T01:47:20+0800",
      "status": "Completed",
      "target_config": "8.102.0.2",
      "task_id": "c5e5a9a52a294302a3667953d4fd1357",
      "task_name": "升级实例热补丁"
    },
    {
      "create_time": "2024-11-16T01:47:20+0800",
      "instance_id": "27d88813dc544177b6777671edeb3a72in14",
      "instance_name": "gauss-7c77",
      "start_time": "2024-11-17T01:47:20+0800",
      "status": "Canceled",
      "target_config": "8.102.0.1",
      "task_id": "574b4727fd344fb7be666cccd02560ae",
      "task_name": "升级实例热补丁"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
