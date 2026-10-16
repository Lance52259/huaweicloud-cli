# ListServices

查询模型服务列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --infer_type
    optional    string    query    推理方式，默认不过滤推理方式。取值包含：
    - real-time：在线服务
    - batch：批量服务
    - [edge: 边缘服务](tag:hc,hk)
  --limit
    optional    integer    query    指定每一页返回的最大条目数，默认为1000。
  --model_id
    optional    string    query    模型ID，在创建AI应用时即可在返回体中获取，也可通过查询AI应用列表接口获取当前用户拥有的AI应用，其中model_id字段即为模型ID。默认不过滤模型ID。
  --offset
    optional    integer    query    分页列表的起始页，默认为0。
  --order
    optional    string    query    排序方式，枚举值如下：
    - asc : 递增排序
    - desc: 递减排序，默认值
  --service_id
    optional    string    query    服务ID，在创建服务时即可在返回体中获取，也可通过查询服务列表接口获取当前用户拥有的服务，其中service_id字段即为服务ID。默认不过滤服务ID。
  --service_name
    optional    string    query    服务名称，由用户创建时指定，默认不过滤服务名。
  --sort_by
    optional    string    query    指定排序字段，枚举值如下：
    - publish_at: 服务发布时间，默认值
    - service_name: 服务名称
    - transition_at：更新时间
  --status
    optional    string    query    服务状态，默认不过滤服务状态，取值包含：
    - running：运行中，服务正常运行。
    - deploying：部署中，服务正在部署，包含打镜像和调度资源部署。
    - concerning：告警，后端实例部分存在异常。
    - failed：失败，服务部署失败，失败原因可以看事件和日志标签页。
    - stopped：停止。
    - finished：只有批量服务会有这个状态，表示运行完成。
    - stopping: 停止中。
    - deleting: 删除中。
    - pending: 待启动，仅在线有这个状态。
    - waiting: 资源排队中，仅在线服务有这个状态。
  --tags
    optional    string    query    标签，默认不过滤标签。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ListServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListServices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "infer_type": "value",
    "limit": 1,
    "model_id": "value",
    "offset": 1,
    "order": "value",
    "service_id": "value",
    "service_name": "value",
    "sort_by": "value",
    "status": "value",
    "tags": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    不分页的情况下符合查询条件的总服务数量。
  count
    integer    当前查询结果的服务数量，不设置offset、limit查询参数时，count与total相同。
  services.[N].failed_times
    integer    服务调用失败次数。
  services.[N].owner
    string    服务归属用户。
  services.[N].due_time
    number    在线服务自动停止时间，距“1970.1.1 0:0:0 UTC”毫秒数，未配置自动停止则不返回。
  services.[N].finished_time
    number    批量服务完成时间，距“1970.1.1 0:0:0 UTC”的毫秒数；仅当服务是批量服务时返回。
  services.[N].infer_type
    string    推理方式，取值包含：
    - real-time：在线服务
    - batch：批量服务
    - [edge：边缘服务](tag:hc,hk)
  services.[N].service_name
    string    服务名称。
  services.[N].description
    string    服务描述。
  services.[N].project
    string    服务归属项目。
  services.[N].invocation_times
    integer    服务的总调用次数。
  services.[N].publish_at
    integer    服务最新的发布时间，距“1970.1.1 0:0:0 UTC”的毫秒数。
  services.[N].workspace_id
    string    工作空间ID。
  services.[N].schedule.[N].duration
    integer    对应时间单位的数值，比如2小时后停止，则time_unit填HOURS，duration填2。
  services.[N].schedule.[N].time_unit
    string    调度时间单位，可选DAYS/HOURS/MINUTES。
  services.[N].schedule.[N].type
    string    调度类型，当前仅支持取值为stop，即运行指定时间后自动停止。
  services.[N].start_time
    number    批量服务启动时间，距“1970.1.1 0:0:0 UTC”的毫秒数；仅当服务是批量服务时返回。
  services.[N].operation_time
    number    当前请求的操作时间。
  services.[N].is_shared
    boolean    是否是订阅的服务。True表示为订阅服务。
  services.[N].service_id
    string    服务ID。
  services.[N].progress
    integer    部署进度，当状态是deploying时返回。
  services.[N].shared_count
    number    订阅的服务数。
  services.[N].tenant
    string    服务归属租户。
  services.[N].status
    string    服务状态，取值包含：
    - running：运行中，服务正常运行。
    - deploying：部署中，服务正在部署，包含打镜像和调度资源部署。
    - concerning：告警，后端实例部分存在异常。
    - failed：失败，服务部署失败，失败原因可以看事件和日志标签页。
    - stopped：停止。
    - finished：只有批量服务会有这个状态，表示运行完成。
  services.[N].is_opened_sample_collection
    string    是否打开数据采集，默认“false”。
  services.[N].transition_at
    number    服务状态转化时间。
  services.[N].is_free
    boolean    服务是否是免费规格类型。
  services.[N].additional_properties.{*}
    string    服务附加属性，未配置则不返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "services": [
    {
      "description": "",
      "failed_times": 1,
      "infer_type": "real-time",
      "invocation_times": 50,
      "is_shared": false,
      "owner": "b575785bcece44beb23597770fb819f9",
      "project": "b575785bcece44beb23597770fb819f9",
      "publish_at": 1243143243,
      "service_id": "195c1f2d-136d-40af-a0f3-db5717d2634a",
      "service_name": "mnist",
      "shared_count": 0,
      "status": "running",
      "tenant": "b575785bcece44beb23597770fb819f9",
      "workspace_id": 0
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
