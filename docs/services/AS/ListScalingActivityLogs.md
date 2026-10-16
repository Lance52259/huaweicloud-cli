# ListScalingActivityLogs

根据输入条件过滤查询伸缩活动日志。查询结果分页显示。可根据起始时间，截止时间，起始行号，记录数进行条件过滤查询。若不加过滤条件默认查询最多20条伸缩活动日志信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_activity_log/{{scaling_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID。
  --end_time
    optional    string    query    查询的截止时间，格式是“yyyy-MM-ddThh:mm:ssZ”。
  --limit
    optional    integer    query    查询记录数，默认20，最大100。
  --start_number
    optional    integer    query    查询的起始行号，默认为0。
  --start_time
    optional    string    query    查询的起始时间，格式是“yyyy-MM-ddThh:mm:ssZ”。
```

## 请求示例

1. 执行 `hcloud AS ListScalingActivityLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListScalingActivityLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "start_number": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud AS ListScalingActivityLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    总记录数。
  start_number
    integer    查询的其实行号。
  limit
    integer    查询记录数。
  scaling_activity_log.[N].status
    string    伸缩活动状态：SUCCESS：成功。FAIL：失败。DOING：伸缩过程中。
  scaling_activity_log.[N].start_time
    string    伸缩活动触发时间，遵循UTC时间。
  scaling_activity_log.[N].end_time
    string    伸缩活动结束时间，遵循UTC时间。
  scaling_activity_log.[N].id
    string    伸缩活动日志ID。
  scaling_activity_log.[N].instance_removed_list
    string    完成伸缩活动且只被移出弹性伸缩组的云服务器名称列表，云服务器名之间以逗号分隔。
  scaling_activity_log.[N].instance_deleted_list
    string    完成伸缩活动且被移出弹性伸缩组并删除的云服务器名称列表，云服务器名之间以逗号分隔。
  scaling_activity_log.[N].instance_added_list
    string    完成伸缩活动且被加入弹性伸缩组的云服务器名称列表，云服务器名之间以逗号分割。
  scaling_activity_log.[N].scaling_value
    integer    伸缩活动中变化（增加或减少）的云服务器数量。
  scaling_activity_log.[N].description
    string    伸缩活动的描述信息。
  scaling_activity_log.[N].instance_value
    integer    伸缩组当前instance值。
  scaling_activity_log.[N].desire_value
    integer    伸缩活动最终desire值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
