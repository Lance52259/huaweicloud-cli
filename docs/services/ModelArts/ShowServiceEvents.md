# ShowServiceEvents

查询服务事件日志，包含服务的操作记录及部署过程中的关键动作、部署失败原因。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID。
  --end_time
    optional    number    query    过滤事件发生时间的截止时间，默认不过滤。
  --event_info
    optional    string    query    事件信息，仅支持英文信息过滤，不支持`(){}';,[]<>/?！￥…&（）【】‘；：”“’。，、？
  --event_type
    optional    string    query    事件类型，枚举值如下：
    - normal：正常事件。
    - abnormal：异常事件。
  --limit
    optional    integer    query    指定每一页返回的最大条目数，默认为1000。
  --offset
    optional    integer    query    分页列表的起始页，默认为0。
  --order
    optional    string    query    排序方式，枚举值如下：
    - asc : 递增排序
    - desc: 递减排序，默认值
  --sort_by
    optional    string    query    指定排序字段，默认为occur_time（事件产生时间）。
  --start_time
    optional    number    query    过滤事件发生时间的起始时间，默认不过滤。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowServiceEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowServiceEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "end_time": 1,
    "event_info": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "start_time": 1
  }
}
```

```bash
hcloud ModelArts ShowServiceEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_name
    string    服务名称。
  total_count
    integer    不分页的情况下符合查询条件的事件总数量。
  service_id
    string    服务ID。
  count
    integer    当前查询结果的事件数量。
  events.[N].event_type
    string    事件类型，取值为：
    - normal：正常事件
    - abnormal：异常事件
  events.[N].event_info
    string    事件信息，当前主要描述部署过程5个阶段的信息，后续可根据情况继续补充。这5个阶段分别是构建镜像、准备环境、调度资源、拉取镜像、启动模型。
  events.[N].occur_time
    number    事件发生时间，距“1970.1.1 0:0:0 UTC”的毫秒数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 9,
  "events": [
    {
      "event_info": "start to deploy service",
      "event_type": "normal",
      "occur_time": 1562597251764
    },
    {
      "event_info": "building image for model [TF 3.0.0]",
      "event_type": "normal",
      "occur_time": 1562597251788
    },
    {
      "event_info": "model (TF 3.0.0) build image success",
      "event_type": "normal",
      "occur_time": 1562597251805
    },
    {
      "event_info": "preparing environment",
      "event_type": "normal",
      "occur_time": 1562597255744
    },
    {
      "event_info": "[TF 3.0.0] prepare environment success",
      "event_type": "normal",
      "occur_time": 1562597275915
    },
    {
      "event_info": "[TF 3.0.0] schedule resource success",
      "event_type": "normal",
      "occur_time": 1562597275921
    },
    {
      "event_info": "[TF 3.0.0] pulling model image",
      "event_type": "normal",
      "occur_time": 1562597275928
    },
    {
      "event_info": "[TF 3.0.0] pull image success",
      "event_type": "normal",
      "occur_time": 1562597332570
    },
    {
      "event_info": "[TF 3.0.0] starting model",
      "event_type": "normal",
      "occur_time": 1562597332582
    }
  ],
  "service_id": "35de3ca9-1bca-4ae7-9cb0-914f30fa7d3e",
  "service_name": "service-07085",
  "total_count": 9
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
