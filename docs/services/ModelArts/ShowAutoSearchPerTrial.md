# ShowAutoSearchPerTrial

根据传入的trial_id，查询指定trial的搜索结果。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-trials/{{trial_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --trial_id
    required    string    path    超参搜索的trial_id。
```

## 请求示例

```bash
hcloud ModelArts ShowAutoSearchPerTrial --cli-profile=profileName --project_id=value --training_job_id=value --trial_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  header.[N]
    array<string>    超参搜索某个trial结果的字段信息。
  data.[N].[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    [
      "False",
      "314",
      "0.0625",
      "19.477163314819336",
      {
        "batch_size": 32,
        "learning_rate": 0.05512301741232006,
        "param/batch_size": 32,
        "param/learning_rate": 0.05512301741232006,
        "trial_index": 0
      },
      "0.0625",
      "tensor(0.0754, device='cuda:0', requires_grad=True)",
      "ae544174",
      "2",
      "0.0625"
    ],
    [
      "True",
      "314",
      "0.0625",
      "19.477163314819336",
      {
        "batch_size": 32,
        "learning_rate": 0.05512301741232006,
        "param/batch_size": 32,
        "param/learning_rate": 0.05512301741232006,
        "trial_index": 0
      },
      "0.0625",
      "tensor(0.0754, device='cuda:0', requires_grad=True)",
      "ae544174",
      "2",
      "0.0625"
    ]
  ],
  "header": [
    "done",
    "pid",
    "best_reward",
    "time_total_s",
    "config",
    "acc",
    "loss",
    "trial_id",
    "training_iteration",
    "reward_attr"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
