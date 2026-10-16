# ListTasks

查询当前部署下所有作业，返回详情列表。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/deployments/{{deployment_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    部署ID，从专业版HiLens控制台部署管理[获取部署列表](getDeploymentListUsingGET.xml)获取
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud HiLens ListTasks/v3 --cli-profile=profileName --project_id=value --deployment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    作业数量
  tasks.[N].name
    string    作业名称
  tasks.[N].timestamp
    string    作业创建时间
  tasks.[N].description
    string    作业描述
  tasks.[N].streams.[N].common
    object    作业参数配置
  tasks.[N].streams.[N].input.data
    object    输入数据
  tasks.[N].streams.[N].input.type
    string    输入类型
  tasks.[N].streams.[N].outputs.[N].data
    object    输出数据
  tasks.[N].streams.[N].outputs.[N].type
    string    输出类型
  tasks.[N].ok_pod_number
    integer    在实例上运行成功的作业数
  tasks.[N].cur_pod_number
    integer    在实例上正在运行的作业数
  tasks.[N].sum_pod_number
    integer    在实例上运行过的作业总数
  tasks.[N].fail_pod_number
    integer    在实例上运行失败的作业数
  tasks.[N].pending_pod_number
    integer    在实例上等待运行的作业数
  tasks.[N].task_status.[N].cause
    string    作业运行失败原因
  tasks.[N].task_status.[N].pod_id
    string    实例id
  tasks.[N].task_status.[N].pod_name
    string    实例名称
  tasks.[N].task_status.[N].task_status
    string    作业在实例上的状态
  tasks.[N].task_id
    string    作业id
  tasks.[N].user_task_id
    string    用户作业id
  tasks.[N].start_time_info.start_time
    string    任务启动时间
  tasks.[N].start_time_info.frequency
    string    任务运行频率（定时任务频率，每天运行还是单次运行）
  tasks.[N].start_time_info.mode
    string    任务运行模式（按时间段运行还是按频率运行）
  tasks.[N].start_time_info.day_time_frame.[N].start
    string    任务开始时间
  tasks.[N].start_time_info.day_time_frame.[N].stop
    string    任务结束时间
  tasks.[N].start_time_info.single_time_frame.[N].start
    string    任务开始时间
  tasks.[N].start_time_info.single_time_frame.[N].stop
    string    任务结束时间
  tasks.[N].source_usage_estimate.cpu
    number    cpu消耗
  tasks.[N].source_usage_estimate.memory
    integer    内存消耗
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"count\": 1,\n    \"tasks\": [\n        {\n            \"name\": \"string\",\n            \"timestamp\": \"string\",\n            \"description\": null,\n            \"streams\": [\n                {\n                    \"common\": null,\n                    \"input\": {\n                        \"type\": \"camera\",\n                        \"data\": {\n                            \"name\": \"string\",\n                            \"create_time\": string,\n                            \"tag\": [\n                                {\n                                    \"config_type\": \"string\"\n                                }\n                            ],\n                            \"id\": \"string\",\n                            \"rtsp\": \"string\"\n                        },\n                        \"template\": false\n                    },\n                    \"outputs\": [\n                        {\n                            \"type\": \"dis\",\n                            \"data\": {\n                                \"projectId\": \"string\",\n                                \"streamId\": \"string\",\n                                \"streamName\": \"string\"\n                            },\n                            \"template\": false\n                        }\n                    ]\n                }\n            ],\n            \"ok_pod_number\": 0,\n            \"cur_pod_number\": 0,\n            \"sum_pod_number\": 1,\n            \"fail_pod_number\": 1,\n            \"pending_pod_number\": 0,\n            \"task_status\": [\n                {\n                    \"pod_id\": \"string\",\n                    \"pod_name\": \"string\",\n                    \"task_status\": \"string\"\n                }\n            ],\n            \"task_id\": \"string\",\n            \"user_task_id\": null,\n        }\n    ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
