# ListUserNotebook

获取用户所属空间的notebook列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/notebooks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    描述。
  --eihealth_project_names
    optional    array<string>    query    空间名称列表。
  --end_create_time
    optional    integer    query    最大创建时间。
  --end_update_time
    optional    integer    query    最大更新时间。
  --image_name
    optional    string    query    镜像名称。
  --is_creator
    optional    boolean    query    是否仅展示当前用户创建的notebook。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --notebook_name
    optional    string    query    notebook名称。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
  --sort_by
    optional    string    query    排序规则，默认更新时间降序，支持根据create_time|update_time排序。
  --sort_dir
    optional    string    query    排序规则，目前默认时间降序。
  --start_create_time
    optional    integer    query    最小创建时间。
  --start_update_time
    optional    integer    query    最小更新时间。
  --statuses
    optional    array<string>    query    作业运行状态列表，支持RUNNING|ABNORMAL|HIBERNATE|SUCCEEDED|CREATING|DELETING|UPDATING|CREATEDFAILED|DELETEDFAILED|UPDATEDFAILED|UNKNOWN。
```

## 请求示例

1. 执行 `hcloud eiHealth ListUserNotebook/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListUserNotebook/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "eihealth_project_names": [
      "value1"
    ],
    "end_create_time": 1,
    "end_update_time": 1,
    "image_name": "value",
    "is_creator": true,
    "limit": 1,
    "notebook_name": "value",
    "offset": 1,
    "sort_by": "value",
    "sort_dir": "value",
    "start_create_time": 1,
    "start_update_time": 1,
    "statuses": [
      "value1"
    ]
  }
}
```

```bash
hcloud eiHealth ListUserNotebook/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    notebook总数
  notebooks.[N].id
    string    notebook ID
  notebooks.[N].name
    string    notebook名称
  notebooks.[N].eihealth_project_id
    string    **参数解释**：
    空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  notebooks.[N].eihealth_project_name
    string    **参数解释**：
    空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  notebooks.[N].description
    string    notebook描述
  notebooks.[N].creator
    string    notebook所属用户
  notebooks.[N].url
    string    notebook访问URL
  notebooks.[N].flavor.cpu_type
    string    **参数解释**：
    cpu架构类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * X86: X86架构
    * ARM：ARM架构
    **默认取值**：
    X86
  notebooks.[N].flavor.cpu
    number    notebook占用的cpu,0.1核为100m,单位为"C"
  notebooks.[N].flavor.gpu
    number    notebook占用的gpu，0.1为使用单卡10%，1为占满单个显卡，1+为使用多个显卡
  notebooks.[N].flavor.gpu_type
    string    **参数解释**：
    gpu架构类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * GPU：支持GPU
    * [Snt9：支持Snt9](tag:hws)
    **默认取值**：
    不涉及
  notebooks.[N].flavor.memory
    number    notebook占用的内存,单位为"G"
  notebooks.[N].status
    string    -
  notebooks.[N].image.image_type
    string    -
  notebooks.[N].image.image_info.source_project_name
    string    源项目名
  notebooks.[N].image.image_info.image_name
    string    镜像名
  notebooks.[N].image.image_info.image_tag
    string    镜像tag名
  notebooks.[N].image.image_info.profile
    string    -
  notebooks.[N].storages.[N].path
    string    notebook存储路径
  notebooks.[N].storages.[N].mount_path
    string    挂载路径，由于目前暂不支持自定义挂载，暂不开放
  notebooks.[N].create_time
    string    notebook创建时间
  notebooks.[N].update_time
    string    notebook更新时间
  notebooks.[N].failed_message
    string    notebook失败信息
  notebooks.[N].events.[N].type
    string    任务启动事件类型
  notebooks.[N].events.[N].count
    integer    任务启动事件发生次数
  notebooks.[N].events.[N].reason
    string    任务启动事件状态
  notebooks.[N].events.[N].message
    string    任务启动事件详细信息
  notebooks.[N].events.[N].first_timestamp
    string    任务启动事件首次上报时间
  notebooks.[N].events.[N].last_timestamp
    string    任务启动事件末次上报时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "notebooks": [
    {
      "create_time": "2020-09-10T10:07:17Z",
      "creator": "notebook_creator",
      "description": "notebook description in here",
      "eihealth_project_id": "project-id",
      "eihealth_project_name": "demo-project",
      "failed_message": "failed massage in here",
      "flavor": {
        "cpu": "1",
        "gpu": "0",
        "memory": "100"
      },
      "id": "DE-7d558ef8-c73d-11ea-964c-0255ac100033",
      "image": {
        "image_info": {
          "image_name": "eihealth-notebook",
          "image_tag": "3.1.0-latest",
          "profile": "PY3",
          "source_project_name": "eihealth-project"
        },
        "image_type": "SYSTEM"
      },
      "name": "notebook-example",
      "status": "Running",
      "storages": [
        {
          "path": "project_name:/example"
        }
      ],
      "update_time": "2020-09-10T10:07:17Z",
      "url": "https://x.x.x.x:0000/0951eb641.../notebook/e4a3b97a.../services/notebook"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
