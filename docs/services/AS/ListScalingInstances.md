# ListScalingInstances

根据输入条件过滤查询弹性伸缩组中实例信息。查询结果分页显示。可根据实例在伸缩组中的生命周期状态，实例健康状态，实例保护状态，起始行号，记录条数进行条件过滤查询。若不加过滤条件默认查询组内最多20条实例信息

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_group_instance/{{scaling_group_id}}/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID。
  --health_status
    optional    string    query    实例健康状态：INITIALIZING：初始化。NORMAL：正常。ERROR：异常
  --life_cycle_state
    optional    string    query    实例在伸缩组中的生命周期状态：INSERVICE： 正在使用。PENDING：正在加入伸缩组。REMOVING：正在移出伸缩组。PENDING_WAIT：正在加入伸缩组：等待。REMOVING_WAIT：正在移出伸缩组：等待。
  --limit
    optional    integer    query    查询的记录条数，默认为20。
  --protect_from_scaling_down
    optional    string    query    实例保护状态：true：已设置实例保护。false：未设置实例保护。
  --start_number
    optional    integer    query    查询的起始行号，默认为0。
```

## 请求示例

1. 执行 `hcloud AS ListScalingInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListScalingInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  },
  "query": {
    "health_status": "value",
    "life_cycle_state": "value",
    "limit": 1,
    "protect_from_scaling_down": "value",
    "start_number": 1
  }
}
```

```bash
hcloud AS ListScalingInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    总记录数。
  start_number
    integer    查询的起始行号。
  limit
    integer    伸缩组实例详情。
  scaling_group_instances.[N].instance_id
    string    实例ID。
  scaling_group_instances.[N].instance_name
    string    实例名称。
  scaling_group_instances.[N].scaling_group_id
    string    实例所在伸缩组ID。
  scaling_group_instances.[N].scaling_group_name
    string    实例所在伸缩组名称。
  scaling_group_instances.[N].life_cycle_state
    string    实例在伸缩组中的生命周期状态：
    
    - INSERVICE：已启用
    - PENDING：正在加入伸缩组
    - PENDING_WAIT：等待（正在加入伸缩组）
    - REMOVING：正在移出伸缩组
    - REMOVING_WAIT：等待（正在移出伸缩组）
    - STANDBY：已备用
    - ENTERING_STANDBY：进入备用状态
  scaling_group_instances.[N].health_status
    string    实例健康状态:INITAILIZING:初始化；NORMAL：正常；ERROR：错误。
  scaling_group_instances.[N].scaling_configuration_name
    string    伸缩配置名称。如果返回为空，表示伸缩配置已经被删除。如果返回MANNUAL_ADD，表示实例为手动加入。
  scaling_group_instances.[N].scaling_configuration_id
    string    伸缩配置ID。
  scaling_group_instances.[N].create_time
    string    实例加入伸缩组的时间，遵循UTC时间。
  scaling_group_instances.[N].protect_from_scaling_down
    boolean    实例的实例保护属性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
