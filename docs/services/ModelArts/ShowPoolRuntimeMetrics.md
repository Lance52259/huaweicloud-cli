# ShowPoolRuntimeMetrics

查询资源实时利用率接口用于获取当前项目下所有资源池的实时利用率信息。该接口适用于以下场景：当用户需要监控资源使用情况、进行资源优化、容量规划或故障排查时，可通过此接口查询资源池的实时利用率，包括CPU、内存、存储等资源的使用情况。使用该接口的前提条件是用户具有访问该项目的权限，并且资源池已存在且处于运行状态。查询操作完成后，接口将返回资源池的实时利用率数据，包含利用率百分比、资源类型、时间戳等详细信息。若用户无权限、资源池不存在或系统无法获取实时数据，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/metrics/runtime/pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowPoolRuntimeMetrics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：资源版本。
    **取值范围**：可选值如下：
    - os.modelarts.xxxxx/v2
  kind
    string    **参数解释**：资源类型。
    **取值范围**：可选值如下：
    - PoolMetricsList
  items.[N].table.allocated.value.cpu
    string    cpu量，即计算资源量。
  items.[N].table.allocated.value.memory
    string    内存。
  items.[N].table.allocated.value.tnt004
    string    GPU卡的数量。
  items.[N].table.allocated.timestamp
    string    UTC时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'。
  items.[N].table.allocated.window
    string    统计间隔，1s表示1秒，1m表示1分钟，1h为1小时。
  items.[N].table.capacity.value.cpu
    string    cpu量，即计算资源量。
  items.[N].table.capacity.value.memory
    string    内存。
  items.[N].table.capacity.value.tnt004
    string    GPU卡的数量。
  items.[N].table.capacity.maxValue.cpu
    string    cpu量，即计算资源量。
  items.[N].table.capacity.maxValue.memory
    string    内存。
  items.[N].table.capacity.maxValue.tnt004
    string    GPU卡的数量。
  items.[N].table.capacity.allValue.cpu
    string    cpu量，即计算资源量。
  items.[N].table.capacity.allValue.memory
    string    内存。
  items.[N].table.capacity.allValue.tnt004
    string    GPU卡的数量。
  items.[N].table.capacity.allMaxValue.cpu
    string    cpu量，即计算资源量。
  items.[N].table.capacity.allMaxValue.memory
    string    内存。
  items.[N].table.capacity.allMaxValue.tnt004
    string    GPU卡的数量。
  items.[N].table.capacity.timestamp
    string    UTC时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'。
  items.[N].table.capacity.window
    string    统计间隔，1s表示1秒，1m表示1分钟，1h为1小时。
  items.[N].table.available.value.cpu
    string    cpu量，即计算资源量。
  items.[N].table.available.value.memory
    string    内存。
  items.[N].table.available.value.tnt004
    string    GPU卡的数量。
  items.[N].table.available.maxValue.cpu
    string    cpu量，即计算资源量。
  items.[N].table.available.maxValue.memory
    string    内存。
  items.[N].table.available.maxValue.tnt004
    string    GPU卡的数量。
  items.[N].table.available.timestamp
    string    UTC时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'。
  items.[N].table.available.window
    string    统计间隔，1s表示1秒，1m表示1分钟，1h为1小时。
  items.[N].table.workload.allocated.infer
    integer    旧版模型部署作业数量。
  items.[N].table.workload.allocated.notebook
    integer    开发环境作业数量。
  items.[N].table.workload.allocated.train
    integer    训练作业数量。
  items.[N].table.workload.allocated.warmUpTask
    integer    权重预热作业数量。
  items.[N].table.workload.allocated.x-infer
    integer    模型部署作业数量。
  items.[N].table.workload.allocated.sum
    integer    所有作业总和。
  items.[N].table.workload.queue.infer
    integer    旧版模型部署作业数量。
  items.[N].table.workload.queue.notebook
    integer    开发环境作业数量。
  items.[N].table.workload.queue.train
    integer    训练作业数量。
  items.[N].table.workload.queue.warmUpTask
    integer    权重预热作业数量。
  items.[N].table.workload.queue.x-infer
    integer    模型部署作业数量。
  items.[N].table.workload.queue.sum
    integer    所有作业总和。
  items.[N].table.workload.timestamp
    string    UTC时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'。
  items.[N].table.workload.window
    string    统计间隔，1s表示1秒，1m表示一分钟，1h为一小时。
  items.[N].metadata.name
    string    **参数解释**：资源指标的名称。
    **取值范围**：不涉及。
  items.[N].metadata.labels
    object    **参数解释**：资源指标的标签信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "metadata": {
        "name": "hougang-rse-pool"
      },
      "table": {
        "allocated": {
          "timestamp": "2022-03-30T07:09:10Z",
          "value": {
            "cpu": 5,
            "memory": "15548Mi",
            "tnt004": "1073m"
          },
          "window": "1m"
        },
        "available": {
          "maxValue": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "timestamp": "2022-03-30T07:09:10Z",
          "value": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "window": "1m"
        },
        "capacity": {
          "maxValue": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "timestamp": "2022-03-30T07:09:10Z",
          "value": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "window": "1m"
        },
        "workload": {
          "allocated": {
            "infer": 0,
            "notebook": 0,
            "sum": 4,
            "train": 2,
            "warmUpTask": 1,
            "x-infer": 1
          },
          "queue": {
            "infer": 0,
            "notebook": 0,
            "sum": 3,
            "train": 3,
            "warmUpTask": 0,
            "x-infer": 0
          },
          "timestamp": "2022-03-30T07:09:10Z",
          "window": "1m"
        }
      }
    }
  ],
  "kind": "PoolMetricsList"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
