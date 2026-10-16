# ShowTaskInstances

获取子任务实例信息

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/{{job_id}}/tasks/{{task_name}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --job_id
    required    string    path    作业id
  --task_name
    required    string    path    子任务名称
  --task_index
    optional    string    query    子任务的并发序号
```

## 请求示例

1. 执行 `hcloud eiHealth ShowTaskInstances/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ShowTaskInstances/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "job_id": "value",
    "project_id": "value",
    "task_name": "value"
  },
  "query": {
    "task_index": "value"
  }
}
```

```bash
hcloud eiHealth ShowTaskInstances/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    实例个数
  instances.[N].status.phase
    string    实例执行状态
  instances.[N].status.pod_ip
    string    实例IP
  instances.[N].status.host_ip
    string    实例所在节点IP
  instances.[N].status.host_name
    string    计算节点的名称
  instances.[N].status.start_time
    string    实例创建时间
  instances.[N].status.container_statuses.[N].restart_count
    integer    重启次数
  instances.[N].metadata.name
    string    实例名称
  instances.[N].metadata.namespace
    string    命名空间
  instances.[N].spec.containers.[N].resources.limits.cpu
    string    CPU限制值
  instances.[N].spec.containers.[N].resources.limits.memory
    string    内存限制值
  instances.[N].spec.containers.[N].resources.requests.cpu
    string    CPU申请值
  instances.[N].spec.containers.[N].resources.requests.memory
    string    内存申请值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "instances": [
    {
      "metadata": {
        "name": "string",
        "namespace": "default"
      },
      "spec": {
        "containers": [
          {
            "resources": {
              "limits": {
                "cpu": "string",
                "memory": "string"
              },
              "requests": {
                "cpu": "string",
                "memory": "string"
              }
            }
          }
        ]
      },
      "status": {
        "container_statuses": [
          {
            "restart_count": 0
          }
        ],
        "host_ip": "192.168.0.1",
        "host_name": "health-f789d9c5-e8e6-44e7-84fb-8e234bba1cee",
        "phase": "Failed",
        "pod_ip": "192.168.0.1",
        "start_time": "2021-01-30T02:34:36Z"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
