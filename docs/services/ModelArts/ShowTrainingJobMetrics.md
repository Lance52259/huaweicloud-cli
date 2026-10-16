# ShowTrainingJobMetrics

查询训练作业指定任务的运行指标。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/metrics/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    训练作业的任务名称。可从训练作业详情中的status.tasks字段中获取。
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
```

## 请求示例

```bash
hcloud ModelArts ShowTrainingJobMetrics --cli-profile=profileName --project_id=value --task_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].metric
    string    运行指标，可选值如下：
    - cpuUsage：CPU使用率
    - memUsage：物理内存使用率
    - gpuUtil：GPU使用率
    - gpuMemUsage：显存使用率
    - npuUtil：NPU使用率
    - npuMemUsage：NPU显存使用率
  metrics.[N].value.[N]
    array<number>    运行指标对应数值，1min统计一个平均值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "metric": "cpuUsage",
      "value": [
        -1,
        -1,
        2.43,
        4.524,
        6.714,
        12.422,
        9.214,
        5.36,
        7.5,
        10.088,
        8.975,
        11.423,
        11.548,
        14.563,
        16.833
      ]
    },
    {
      "metric": "memUsage",
      "value": [
        -1,
        -1,
        0.04,
        0.521,
        1.652,
        4.252,
        6.433,
        7.384,
        7.982,
        8.718,
        9.365,
        9.881,
        10.192,
        9.994,
        9.005
      ]
    },
    {
      "metric": "gpuUtil",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    },
    {
      "metric": "gpuMemUsage",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    },
    {
      "metric": "npuUtil",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    },
    {
      "metric": "npuMemUsage",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
