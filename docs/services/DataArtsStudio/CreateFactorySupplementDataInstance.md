# CreateFactorySupplementDataInstance

创建一个补数据实例。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/supplement-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    当前作业的空间ID
  --end_date
    required    string    body    补数据结束时间
  --job_name
    required    string    body    作业名称
  --name
    required    string    body    补数据实例名称
  --parallel
    required    integer    body    并行周期数
  --start_date
    required    string    body    补数据开始时间
  --depend_jobs.[N].job_name
    optional    string    body    依赖的作业名称
  --depend_jobs.[N].workspace_id
    optional    string    body    依赖的作业名称的空间ID
  --force
    optional    string    body    当前有补数据实例在运行时，是否强制补数据
  --is_day_granularity
    optional    boolean    body    是否按天粒度补数据
  --is_stop_when_fail
    optional    boolean    body    失败时作业是否停止
  --priority
    optional    integer    body    优先级
  --reverse_order
    optional    integer    body    按照时间倒序补跑
  --supplement_data_instance_time.days.[N]
    optional    array<string>    body    离散的天
  --supplement_data_instance_time.time_of_day
    optional    string    body    指定天中的时间段
  --supplement_data_run_time.day_of_month
    optional    string    body    每个月的哪几天可以补数据，如每月1号，3号，表示：1,3
  --supplement_data_run_time.day_of_week
    optional    string    body    每周的星期几可以补数据，如：每周一，周三的每天10点15分到23点30分。
  --supplement_data_run_time.time_of_day
    optional    string    body    每天的可补数据时间段，如：每天的10点15分到23点30分，表示：10:15-23:30
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateFactorySupplementDataInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateFactorySupplementDataInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "depend_jobs": [
      {
        "job_name": "value",
        "workspace_id": "value"
      }
    ],
    "end_date": "value",
    "force": "value",
    "is_day_granularity": true,
    "is_stop_when_fail": true,
    "job_name": "value",
    "name": "value",
    "parallel": 1,
    "priority": 1,
    "reverse_order": 1,
    "start_date": "value",
    "supplement_data_instance_time": {
      "days": [
        {}
      ],
      "time_of_day": "value"
    },
    "supplement_data_run_time": {
      "day_of_month": "value",
      "day_of_week": "value",
      "time_of_day": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateFactorySupplementDataInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
