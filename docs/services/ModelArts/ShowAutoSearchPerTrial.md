# ShowAutoSearchPerTrial

根据传入的trial_id，查询指定trial的搜索结果。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-trials/{{trial_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ModelArts ShowAutoSearchPerTrial --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
