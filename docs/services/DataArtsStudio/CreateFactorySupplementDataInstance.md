# CreateFactorySupplementDataInstance

创建一个补数据实例。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/supplement-data`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateFactorySupplementDataInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateFactorySupplementDataInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "depend_jobs": [
      {
        "job_name": "作业DLI-SQL-测试22",
        "workspace_id": "0aa37090b4dc4ee8abd0cec3d3117a90"
      }
    ],
    "end_date": "2023-09-05T23:59:59 +08",
    "force": true,
    "is_day_granularity": true,
    "is_stop_when_fail": true,
    "job_name": "job_0087",
    "name": "P_job_4230_20230905_1549471",
    "parallel": 1,
    "priority": 2,
    "reverse_order": 0,
    "start_date": "2023-09-05T00:00:00 +08",
    "supplement_data_instance_time": {
      "days": [
        {}
      ],
      "time_of_day": "00:00-23:59"
    },
    "supplement_data_run_time": {
      "day_of_month": "string",
      "day_of_week": "string",
      "time_of_day": "01:03-02:00"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateFactorySupplementDataInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
