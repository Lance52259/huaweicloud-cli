# ShowScalingV2Policy

查询指定弹性伸缩策略信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v2/{{project_id}}/scaling_policy/{{scaling_policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_policy_id
    required    string    path    伸缩组ID。
```

## 请求示例

```bash
hcloud AS ShowScalingV2Policy --cli-profile=profileName --project_id=value --scaling_policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scaling_policy.scaling_policy_name
    string    伸缩策略名称。
  scaling_policy.scaling_policy_id
    string    伸缩策略ID。
  scaling_policy.scaling_resource_id
    string    伸缩资源ID。
  scaling_policy.scaling_resource_type
    string    伸缩资源类型。伸缩组：SCALING_GROUP。带宽：BANDWIDTH。
  scaling_policy.policy_status
    string    伸缩策略状态。INSERVICE：使用中。PAUSED：停止。EXECUTING：执行中。
  scaling_policy.scaling_policy_type
    string    伸缩策略类型：ALARM：告警策略，此时alarm_id有返回，scheduled_policy不会返回。SCHEDULED：定时策略，此时alarm_id不会返回，scheduled_policy有返回，并且recurrence_type、recurrence_value、start_time和end_time不会返回。RECURRENCE：周期策略，此时alarm_id不会返回，scheduled_policy有返回，并且recurrence_type、recurrence_value、start_time和end_time有返回。
  scaling_policy.alarm_id
    string    告警ID。
  scaling_policy.scheduled_policy.launch_time
    string    触发时间，遵循UTC时间。如果scaling_policy_type为SCHEDULED，则格式为：YYYY-MM-DDThh:mmZ。如果scaling_policy_type为RECURRENCE，则格式为：hh:mm。
  scaling_policy.scheduled_policy.recurrence_type
    string    周期触发类型，scaling_policy_type为RECURRENCE时该项必选。Daily：每天执行一次。Weekly：每周指定天执行一次。Monthly：每月指定天执行一次。
  scaling_policy.scheduled_policy.recurrence_value
    string    周期触发任务数值，scaling_policy_type为RECURRENCE时该项必选。类型为Daily时，该字段为null，表示每天执行类型为Weekly时，该字段取值范围为1-7，1表示星期日，以此类推，以”,”分割，例如：1,3,5。类型为Monthly时，该字段取值范围为1-31，分别表示每月的日期，以“,”分割，例如：1,10,13,28。说明：- 当recurrence_type类型为Daily时，recurrence_value参数不生效。
  scaling_policy.scheduled_policy.start_time
    string    周期策略重复执行开始时间，遵循UTC时间。默认为当前时间，格式为：YYYY-MM-DDThh：mZ
  scaling_policy.scheduled_policy.end_time
    string    周期策略重复执行结束时间，遵循UTC时间，scaling_policy_type为RECURRENCE时该项必选。当为周期类型策略时，不得早于当前时间和开始时间。格式为：YYYY-MM-DDThh：mmZ
  scaling_policy.scaling_policy_action.operation
    string    操作选项，默认为ADD。
    当scaling_resource_type为SCALING_GROUP，支持如下操作：
    - ADD：增加
    - REMOVE/REDUCE：减少
    - SET：设置为
    当scaling_resource_type为BANDWIDTH，支持如下操作：
    - ADD：增加
    - REDUCE：减少
    - SET：设置为
  scaling_policy.scaling_policy_action.size
    integer    操作大小，取值范围为0到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size为实例个数,取值范围为0-300的整数，默认为1。当scaling_resource_type为BANDWIDTH时，size表示带宽大小，单位为Mbit/s，取值范围为1到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size和percentage参数只能选其中一个进行配置。
  scaling_policy.scaling_policy_action.percentage
    integer    操作百分比，取值为0到20000的整数。当scaling_resource_type为SCALING_GROUP时，size和instance_percentage参数均无配置，则size默认为1。当scaling_resource_type为BANDWIDTH时，不支持配置instance_percentage参数。
  scaling_policy.scaling_policy_action.limits
    integer    操作限制。当scaling_resource_type为BANDWIDTH，且operation不为SET时，limits参数生效，单位为Mbit/s。此时，当operation为ADD时，limits表示带宽可调整的上限；当operation为REDUCE时，limits表示带宽可调整的下限。
  scaling_policy.interval_alarm_actions.[N].operation
    string    操作选项，默认为ADD。
    当scaling_resource_type为SCALING_GROUP，支持如下操作：
    ADD：增加
    REMOVE/REDUCE：减少
    SET：设置为
    当scaling_resource_type为BANDWIDTH，支持如下操作：
    ADD：增加
    REDUCE：减少
  scaling_policy.interval_alarm_actions.[N].limits
    integer    操作限制。当scaling_resource_type为BANDWIDTH，且operation不为SET时，limits参数生效，单位为Mbit/s。此时，当operation为ADD时，limits表示带宽可调整的上限；当operation为REDUCE时，limits表示带宽可调整的下限。
  scaling_policy.interval_alarm_actions.[N].size
    integer    操作大小，取值范围为0到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size为实例个数,取值范围为0-300的整数，默认为1。当scaling_resource_type为BANDWIDTH时，size表示带宽大小，单位为Mbit/s，取值范围为1到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size和percentage参数只能选其中一个进行配置。
  scaling_policy.interval_alarm_actions.[N].lower_bound
    number    -
  scaling_policy.interval_alarm_actions.[N].upper_bound
    number    -
  scaling_policy.interval_alarm_actions.[N].percentage
    integer    操作百分比，取值为0到20000的整数。当scaling_resource_type为SCALING_GROUP时，size和instance_percentage参数均无配置，则size默认为1。当scaling_resource_type为BANDWIDTH时，不支持配置instance_percentage参数。
  scaling_policy.cool_down_time
    integer    冷却时间，取值范围0-86400，默认为300，单位是秒。
  scaling_policy.create_time
    string    创建伸缩策略时间，遵循UTC时间
  scaling_policy.meta_data.metadata_bandwidth_share_type
    string    伸缩带宽策略中带宽对应的共享类型
  scaling_policy.meta_data.metadata_eip_id
    string    伸缩带宽策略中带宽对应的EIP的ID
  scaling_policy.meta_data.metadata_eip_address
    string    伸缩带宽策略中带宽对应的EIP地址
  scaling_policy.description
    string    伸缩策略描述（1-256个字符）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scaling_policy": {
    "alarm_id": "al1513822380493GvlJKZwA8",
    "cool_down_time": 900,
    "create_time": "2018-03-21T08:03:35Z",
    "meta_data": {
      "metadata_eip_address": "255.255.255.255",
      "metadata_eip_id": "263f0886-de6a-4e21-ad83-814ca9f3844e"
    },
    "policy_status": "INSERVICE",
    "scaling_policy_action": {
      "limits": 111,
      "operation": "ADD",
      "size": 1
    },
    "scaling_policy_id": "906f73ff-56e8-41b2-a005-8157d0c60361",
    "scaling_policy_name": "hth_aspolicy_1",
    "scaling_policy_type": "ALARM",
    "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
    "scaling_resource_type": "BANDWIDTH"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
