# ListScalingV2Policies

根据输入条件过滤查询弹性伸缩策略。查询结果分页显示。查询弹性伸缩策略V2版本与V1版本的区别在于，V2版本响应含伸缩资源类型。可根据伸缩策略名称，策略类型，伸缩策略ID，起始行号，记录数进行条件过滤查询。若不加过滤条件默认查询该租户下指定资源下最多20条伸缩策略信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v2/{{project_id}}/scaling_policy/{{scaling_resource_id}}/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_resource_id
    required    string    path    伸缩组ID。
  --limit
    optional    integer    query    查询记录数，默认20，最大100。
  --scaling_policy_id
    optional    string    query    伸缩策略ID。
  --scaling_policy_name
    optional    string    query    伸缩策略名称。
  --scaling_policy_type
    optional    string    query    策略类型：
    
    - 告警策略：ALARM
    - 定时策略：SCHEDULED
    - 周期策略：RECURRENCE
  --start_number
    optional    integer    query    查询的起始行号，默认为0。
```

## 请求示例

1. 执行 `hcloud AS ListScalingV2Policies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListScalingV2Policies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "scaling_resource_id": "value"
  },
  "query": {
    "limit": 1,
    "scaling_policy_id": "value",
    "scaling_policy_name": "value",
    "scaling_policy_type": "value",
    "start_number": 1
  }
}
```

```bash
hcloud AS ListScalingV2Policies --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    查询记录数。
  scaling_policies.[N].scaling_policy_name
    string    伸缩策略名称。
  scaling_policies.[N].scaling_policy_id
    string    伸缩策略ID。
  scaling_policies.[N].scaling_resource_id
    string    伸缩资源ID。
  scaling_policies.[N].scaling_resource_type
    string    伸缩资源类型。伸缩组：SCALING_GROUP。带宽：BANDWIDTH。
  scaling_policies.[N].policy_status
    string    伸缩策略状态。INSERVICE：使用中。PAUSED：停止。EXECUTING：执行中。
  scaling_policies.[N].scaling_policy_type
    string    伸缩策略类型：ALARM：告警策略，此时alarm_id有返回，scheduled_policy不会返回。SCHEDULED：定时策略，此时alarm_id不会返回，scheduled_policy有返回，并且recurrence_type、recurrence_value、start_time和end_time不会返回。RECURRENCE：周期策略，此时alarm_id不会返回，scheduled_policy有返回，并且recurrence_type、recurrence_value、start_time和end_time有返回。
  scaling_policies.[N].alarm_id
    string    告警ID。
  scaling_policies.[N].scheduled_policy.launch_time
    string    触发时间，遵循UTC时间。如果scaling_policy_type为SCHEDULED，则格式为：YYYY-MM-DDThh:mmZ。如果scaling_policy_type为RECURRENCE，则格式为：hh:mm。
  scaling_policies.[N].scheduled_policy.recurrence_type
    string    周期触发类型，scaling_policy_type为RECURRENCE时该项必选。Daily：每天执行一次。Weekly：每周指定天执行一次。Monthly：每月指定天执行一次。
  scaling_policies.[N].scheduled_policy.recurrence_value
    string    周期触发任务数值，scaling_policy_type为RECURRENCE时该项必选。类型为Daily时，该字段为null，表示每天执行类型为Weekly时，该字段取值范围为1-7，1表示星期日，以此类推，以”,”分割，例如：1,3,5。类型为Monthly时，该字段取值范围为1-31，分别表示每月的日期，以“,”分割，例如：1,10,13,28。说明：- 当recurrence_type类型为Daily时，recurrence_value参数不生效。
  scaling_policies.[N].scheduled_policy.start_time
    string    周期策略重复执行开始时间，遵循UTC时间。默认为当前时间，格式为：YYYY-MM-DDThh：mZ
  scaling_policies.[N].scheduled_policy.end_time
    string    周期策略重复执行结束时间，遵循UTC时间，scaling_policy_type为RECURRENCE时该项必选。当为周期类型策略时，不得早于当前时间和开始时间。格式为：YYYY-MM-DDThh：mmZ
  scaling_policies.[N].scaling_policy_action.operation
    string    操作选项，默认为ADD。
    当scaling_resource_type为SCALING_GROUP，支持如下操作：
    - ADD：增加
    - REMOVE/REDUCE：减少
    - SET：设置为
    当scaling_resource_type为BANDWIDTH，支持如下操作：
    - ADD：增加
    - REDUCE：减少
    - SET：设置为
  scaling_policies.[N].scaling_policy_action.size
    integer    操作大小，取值范围为0到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size为实例个数,取值范围为0-300的整数，默认为1。当scaling_resource_type为BANDWIDTH时，size表示带宽大小，单位为Mbit/s，取值范围为1到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size和percentage参数只能选其中一个进行配置。
  scaling_policies.[N].scaling_policy_action.percentage
    integer    操作百分比，取值为0到20000的整数。当scaling_resource_type为SCALING_GROUP时，size和instance_percentage参数均无配置，则size默认为1。当scaling_resource_type为BANDWIDTH时，不支持配置instance_percentage参数。
  scaling_policies.[N].scaling_policy_action.limits
    integer    操作限制。当scaling_resource_type为BANDWIDTH，且operation不为SET时，limits参数生效，单位为Mbit/s。此时，当operation为ADD时，limits表示带宽可调整的上限；当operation为REDUCE时，limits表示带宽可调整的下限。
  scaling_policies.[N].interval_alarm_actions.[N].operation
    string    操作选项，默认为ADD。
    当scaling_resource_type为SCALING_GROUP，支持如下操作：
    ADD：增加
    REMOVE/REDUCE：减少
    SET：设置为
    当scaling_resource_type为BANDWIDTH，支持如下操作：
    ADD：增加
    REDUCE：减少
  scaling_policies.[N].interval_alarm_actions.[N].limits
    integer    操作限制。当scaling_resource_type为BANDWIDTH，且operation不为SET时，limits参数生效，单位为Mbit/s。此时，当operation为ADD时，limits表示带宽可调整的上限；当operation为REDUCE时，limits表示带宽可调整的下限。
  scaling_policies.[N].interval_alarm_actions.[N].size
    integer    操作大小，取值范围为0到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size为实例个数,取值范围为0-300的整数，默认为1。当scaling_resource_type为BANDWIDTH时，size表示带宽大小，单位为Mbit/s，取值范围为1到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size和percentage参数只能选其中一个进行配置。
  scaling_policies.[N].interval_alarm_actions.[N].lower_bound
    number    -
  scaling_policies.[N].interval_alarm_actions.[N].upper_bound
    number    -
  scaling_policies.[N].interval_alarm_actions.[N].percentage
    integer    操作百分比，取值为0到20000的整数。当scaling_resource_type为SCALING_GROUP时，size和instance_percentage参数均无配置，则size默认为1。当scaling_resource_type为BANDWIDTH时，不支持配置instance_percentage参数。
  scaling_policies.[N].cool_down_time
    integer    冷却时间，取值范围0-86400，默认为300，单位是秒。
  scaling_policies.[N].create_time
    string    创建伸缩策略时间，遵循UTC时间
  scaling_policies.[N].meta_data.metadata_bandwidth_share_type
    string    伸缩带宽策略中带宽对应的共享类型
  scaling_policies.[N].meta_data.metadata_eip_id
    string    伸缩带宽策略中带宽对应的EIP的ID
  scaling_policies.[N].meta_data.metadata_eip_address
    string    伸缩带宽策略中带宽对应的EIP地址
  scaling_policies.[N].description
    string    伸缩策略描述（1-256个字符）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 20,
  "scaling_policies": [
    {
      "cool_down_time": 900,
      "create_time": "2017-08-31T03:02:41Z",
      "policy_status": "INSERVICE",
      "scaling_policy_action": {
        "operation": "ADD",
        "size": 1
      },
      "scaling_policy_id": "803a35a5-38fb-4d27-a042-496c14bc1fb8",
      "scaling_policy_name": "as-policy-7a75",
      "scaling_policy_type": "RECURRENCE",
      "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
      "scaling_resource_type": "SCALING_GROUP",
      "scheduled_policy": {
        "end_time": "2017-09-01T03:08Z",
        "launch_time": "03:30",
        "recurrence_type": "Daily",
        "start_time": "2017-08-28T03:08Z"
      }
    },
    {
      "cool_down_time": 900,
      "create_time": "2017-08-31T07:35:05Z",
      "policy_status": "INSERVICE",
      "scaling_policy_action": {
        "operation": "ADD",
        "size": 1
      },
      "scaling_policy_id": "535fd67e-276b-409c-879e-52f4e09e14bb",
      "scaling_policy_name": "as-policy-7a75",
      "scaling_policy_type": "RECURRENCE",
      "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
      "scaling_resource_type": "SCALING_GROUP",
      "scheduled_policy": {
        "end_time": "2017-09-01T21:08Z",
        "launch_time": "21:30",
        "recurrence_type": "Daily",
        "start_time": "2017-08-28T21:08Z"
      }
    },
    {
      "cool_down_time": 900,
      "create_time": "2017-08-31T07:41:06Z",
      "policy_status": "INSERVICE",
      "scaling_policy_action": {
        "operation": "ADD",
        "size": 1
      },
      "scaling_policy_id": "37df92f8-73cb-469e-a420-c15f445d2ee1",
      "scaling_policy_name": "as-policy-7a75",
      "scaling_policy_type": "RECURRENCE",
      "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
      "scaling_resource_type": "SCALING_GROUP",
      "scheduled_policy": {
        "end_time": "2017-09-01T22:08Z",
        "launch_time": "22:30",
        "recurrence_type": "Daily",
        "start_time": "2017-08-28T22:08Z"
      }
    }
  ],
  "start_number": 0,
  "total_number": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
