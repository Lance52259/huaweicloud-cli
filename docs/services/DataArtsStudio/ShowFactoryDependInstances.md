# ShowFactoryDependInstances

查询实例的上下游依赖

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/instances/{{instance_id}}/depend-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    integer    path    作业实例id，可通过作业实例列表接口获取。
  --depth
    optional    integer    query    默认值为1, depth是上下游依赖查询的层级深度，例如 depth=1 只查直接依赖，depth=2 查到依赖的依赖。单次查询可返回的最大深度为50层。
  --latest
    optional    boolean    query    默认值为true, 当latest=true的时候，控制是否只返回每个依赖任务的最新实例，true 时只返回endTime 最晚的执行记录，false 时返回所有历史实例。
  --relation
    optional    string    query    支持选择查询实例的直接上游、直接下游或者是直接上下游，取值为 parent、child、both，默认为both。
    - parent：直接上游实例
    - child：直接下游实例
    - both：直接上下游实例
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowFactoryDependInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowFactoryDependInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": 1,
    "project_id": "value"
  },
  "query": {
    "depth": 1,
    "latest": true,
    "relation": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowFactoryDependInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  depend_instances_info.[N].id
    integer    实例ID。
  depend_instances_info.[N].job_id
    integer    作业id。
  depend_instances_info.[N].job_name
    string    作业名称。
  depend_instances_info.[N].directory_path
    string    作业路径。
  depend_instances_info.[N].force_success
    boolean    实例是否是执行了强制成功。
  depend_instances_info.[N].ignore_success
    boolean    实例是否是执行了忽略失败。
  depend_instances_info.[N].parent_instance_ids.[N]
    array<integer>    依赖的上游实例ID。
  depend_instances_info.[N].plan_time
    integer    计划开始时间。
  depend_instances_info.[N].running_time
    integer    运行时长，单位：毫秒。
    - 当实例是运行中时，运行时长为当前时间减去开始时间；
    - 当实例运行结束时，运行时长为结束时间减去开始时间；
  depend_instances_info.[N].start_time
    integer    开始时间。
  depend_instances_info.[N].end_time
    integer    结束时间。
  depend_instances_info.[N].status
    string    实例状态。
  depend_instances_info.[N].submit_time
    integer    提交时间。
  depend_instances_info.[N].version
    integer    版本号。
  depend_instances_info.[N].workspace_id
    string    所在的工作空间ID。
  depend_instances_info.[N].workspace_name
    string    所在的工作空间名称。
  depend_instances_info.[N].avg_execute_time_ms
    integer    作业平均执行时长，单位：毫秒。
  total
    integer    返回的实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "depend_instances_info": [
    "string"
  ],
  "total": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.0137",
  "error_msg": "Job instance does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
