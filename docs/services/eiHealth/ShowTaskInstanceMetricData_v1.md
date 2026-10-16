# ShowTaskInstanceMetricData

获取子任务中实例的资源监控数据

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/{{job_id}}/tasks/{{task_name}}/instances/{{instance_name}}/metric-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --instance_name
    required    string    path    子任务实例名称
  --job_id
    required    string    path    作业id
  --task_name
    required    string    path    子任务名称
  --metric_name
    required    string    query    查询的监控指标名称
  --from_time
    optional    integer    query    查询监控数据起始时间，UNIX时间戳，单位毫秒，不填时默认为当前时间
  --method
    optional    string    query    统计方法。枚举值，取值范围：maximum（最大值）、minimum（最小值）、average（平均值），不填时默认为maximum
  --task_index
    optional    string    query    子任务的并发序号
  --to_time
    optional    integer    query    查询监控数据截止时间，UNIX时间戳，单位毫秒，不填时默认为当前时间
```

## 请求示例

1. 执行 `hcloud eiHealth ShowTaskInstanceMetricData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ShowTaskInstanceMetricData/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "instance_name": "value",
    "job_id": "value",
    "project_id": "value",
    "task_name": "value"
  },
  "query": {
    "from_time": 1,
    "method": "value",
    "metric_name": "value",
    "task_index": "value",
    "to_time": 1
  }
}
```

```bash
hcloud eiHealth ShowTaskInstanceMetricData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_points.[N].timestamp
    integer    时间戳
  data_points.[N].unit
    string    数据单位
  data_points.[N].value
    number    统计结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
