# UpdateTask

编辑作业。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/deployments/{{deployment_id}}/task/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    部署ID，从专业版HiLens控制台部署管理[获取部署列表](getDeploymentListUsingGET.xml)获取
  --task_id
    required    string    path    作业ID，从专业版HiLens控制台作业管理[获取作业列表](listTasksUsingGET.xml)获取
  --data.streams.[N].input.data
    required    object    body    输入数据
  --data.streams.[N].input.type
    required    string    body    输入类型
  --data.streams.[N].outputs.[N].data
    required    object    body    输出数据
  --data.streams.[N].outputs.[N].type
    required    string    body    输出类型
  --name
    required    string    body    作业名称
  --business
    optional    string    body    作业动作，创建作业或者是删除作业又或是更新作业等
  --data.source_usage_estimate.cpu
    optional    number    body    cpu消耗
  --data.source_usage_estimate.memory
    optional    integer    body    内存消耗
  --data.start_time_info.day_time_frame.[N].start
    optional    string    body    任务开始时间
  --data.start_time_info.day_time_frame.[N].stop
    optional    string    body    任务结束时间
  --data.start_time_info.frequency
    optional    string    body    任务运行频率（定时任务频率，每天运行还是单次运行）
  --data.start_time_info.mode
    optional    string    body    任务运行模式（按时间段运行还是按频率运行）
  --data.start_time_info.single_time_frame.[N].start
    optional    string    body    任务开始时间
  --data.start_time_info.single_time_frame.[N].stop
    optional    string    body    任务结束时间
  --data.start_time_info.start_time
    optional    string    body    任务启动时间
  --data.streams.[N].common
    optional    object    body    作业参数配置
  --data.task_id
    optional    string    body    作业id
  --description
    optional    string    body    作业描述
  --instance_id
    optional    string    body    实例ID，非必选
  --timestamp
    optional    string    body    时间戳，非必选
```

## 请求示例

1. 执行 `hcloud HiLens UpdateTask/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UpdateTask/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business": "value",
    "data": {
      "source_usage_estimate": {
        "cpu": 1,
        "memory": 1
      },
      "start_time_info": {
        "day_time_frame": [
          {
            "start": "value",
            "stop": "value"
          }
        ],
        "frequency": "value",
        "mode": "value",
        "single_time_frame": [
          {
            "start": "value",
            "stop": "value"
          }
        ],
        "start_time": "value"
      },
      "streams": [
        {
          "common": "value",
          "input": {
            "data": "value",
            "type": "value"
          },
          "outputs": [
            {
              "data": "value",
              "type": "value"
            }
          ]
        }
      ],
      "task_id": "value"
    },
    "description": "value",
    "instance_id": "value",
    "name": "value",
    "timestamp": "value"
  },
  "path": {
    "deployment_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud HiLens UpdateTask/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    作业id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
