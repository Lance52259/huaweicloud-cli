# ShowAutoSearchTrials

查询超参搜索所有trial的结果。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-trials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --limit
    optional    integer    query    返回的数据条目数。
  --offset
    optional    integer    query    **参数解释**：分页列表的起始页。
    **约束限制**：最小为0。例如设置为0，则表示从第一页开始查询。
    **取值范围**：不涉及。
    **默认取值**：默认为0。
```

## 请求示例

```bash
hcloud ModelArts ShowAutoSearchTrials --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    超参搜索所有trial结果的个数。
  count
    integer    超参搜索所有trial结果的当前页展示个数。
  limit
    integer    超参搜索所有trial结果的当前页展示个数最大值。
  offset
    integer    超参搜索所有trial结果的当前页数。
  group_by
    string    分类。
  items.header.[N]
    array<string>    超参搜索所有trial结果的字段信息。
  items.data.[N].[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 8,
  "group_by": "",
  "items": {
    "data": [
      [
        "0",
        "True",
        "314",
        {
          "batch_size": 32,
          "learning_rate": 0.05512301741232006,
          "param/batch_size": 32,
          "param/learning_rate": 0.05512301741232006,
          "trial_index": 0
        },
        "ae544174",
        "2",
        "19.477163314819336",
        "",
        "0.0625",
        "TERMINATED",
        "0.0625",
        "tensor(0.0754, device='cuda:0', requires_grad=True)",
        "0.0625"
      ],
      [
        "1",
        "True",
        "315",
        {
          "batch_size": 32,
          "learning_rate": 0.0785570955603036,
          "param/batch_size": 32,
          "param/learning_rate": 0.0785570955603036,
          "trial_index": 1
        },
        "ae548666",
        "2",
        "3.601897954940796",
        "",
        "0.0",
        "TERMINATED",
        "0.0",
        "tensor(0.0760, device='cuda:0', requires_grad=True)",
        "0.0"
      ],
      [
        "2",
        "True",
        "312",
        {
          "batch_size": 16,
          "learning_rate": 0.04015387428829642,
          "param/batch_size": 16,
          "param/learning_rate": 0.04015387428829642,
          "trial_index": 2
        },
        "ae54c0ea",
        "2",
        "3.5978384017944336",
        "",
        "0.1875",
        "TERMINATED",
        "0.1875",
        "tensor(0.1469, device='cuda:0', requires_grad=True)",
        "0.1875"
      ],
      [
        "3",
        "True",
        "313",
        {
          "batch_size": 32,
          "learning_rate": 0.0340820322164706,
          "param/batch_size": 32,
          "param/learning_rate": 0.0340820322164706,
          "trial_index": 3
        },
        "ae5503c0",
        "2",
        "3.641200304031372",
        "",
        "0.25",
        "TERMINATED",
        "0.25",
        "tensor(0.0716, device='cuda:0', requires_grad=True)",
        "0.25"
      ],
      [
        "4",
        "True",
        "470",
        {
          "batch_size": 32,
          "learning_rate": 0.03656488928171769,
          "param/batch_size": 32,
          "param/learning_rate": 0.03656488928171769,
          "trial_index": 4
        },
        "bef46590",
        "2",
        "3.6120550632476807",
        "",
        "0.09375",
        "TERMINATED",
        "0.09375",
        "tensor(0.0740, device='cuda:0', requires_grad=True)",
        "0.09375"
      ],
      [
        "5",
        "True",
        "499",
        {
          "batch_size": 32,
          "learning_rate": 0.008413169003970163,
          "param/batch_size": 32,
          "param/learning_rate": 0.008413169003970163,
          "trial_index": 5
        },
        "bef578f4",
        "2",
        "3.6379287242889404",
        "",
        "0.1875",
        "TERMINATED",
        "0.1875",
        "tensor(0.0723, device='cuda:0', requires_grad=True)",
        "0.1875"
      ],
      [
        "6",
        "True",
        "528",
        {
          "batch_size": 64,
          "learning_rate": 0.06297447200613912,
          "param/batch_size": 64,
          "param/learning_rate": 0.06297447200613912,
          "trial_index": 6
        },
        "bef5c584",
        "2",
        "3.711118221282959",
        "",
        "0.046875",
        "TERMINATED",
        "0.046875",
        "tensor(0.0381, device='cuda:0', requires_grad=True)",
        "0.046875"
      ],
      [
        "7",
        "True",
        "557",
        {
          "batch_size": 32,
          "learning_rate": 0.04426479392014276,
          "param/batch_size": 32,
          "param/learning_rate": 0.04426479392014276,
          "trial_index": 7
        },
        "bef60684",
        "2",
        "3.6971280574798584",
        "",
        "0.0625",
        "TERMINATED",
        "0.0625",
        "tensor(0.0778, device='cuda:0', requires_grad=True)",
        "0.0625"
      ]
    ],
    "header": [
      "",
      "done",
      "pid",
      "config",
      "trial_id",
      "training_iteration",
      "time_total_s",
      "worker_index",
      "reward_attr",
      "status",
      "acc",
      "loss",
      "best_reward"
    ]
  },
  "limit": 50,
  "offset": 0,
  "total": 8
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
