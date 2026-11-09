# UpdateScalingV2Policy

修改指定弹性伸缩策略。修改弹性伸缩策略V2版本与V1版本的区别在于，V2版本支持修改伸缩资源类型。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/v2/{{project_id}}/scaling_policy/{{scaling_policy_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_policy_id
    required    string    path    伸缩策略ID。
  --alarm_id
    optional    string    body    告警ID，即告警规则的ID，当scaling_policy_type为ALARM时该项必选，此时scheduled_policy不生效。创建告警策略成功后，会自动为该告警ID对应的告警规则的alarm_actions字段增加类型为autoscaling的告警触发动作。告警ID通过查询云监控告警规则列表获取，详见《云监控API参考》的“查询告警规则列表”。
  --cool_down_time
    optional    integer    body    冷却时间，取值范围0-86400，默认为300，单位是秒。
  --description
    optional    string    body    伸缩策略描述（1-256个字符）
  --interval_alarm_actions.[N].limits
    optional    integer    body    操作限制。当scaling_resource_type为BANDWIDTH，且operation不为SET时，limits参数生效，单位为Mbit/s。此时，当operation为ADD时，limits表示带宽可调整的上限；当operation为REDUCE时，limits表示带宽可调整的下限。
  --interval_alarm_actions.[N].lower_bound
    optional    number    body    -
  --interval_alarm_actions.[N].operation
    optional    string    body    操作选项，默认为ADD。
    当scaling_resource_type为SCALING_GROUP，支持如下操作：
    ADD：增加
    REMOVE/REDUCE：减少
    SET：设置为
    当scaling_resource_type为BANDWIDTH，支持如下操作：
    ADD：增加
    REDUCE：减少
  --interval_alarm_actions.[N].percentage
    optional    integer    body    操作百分比，取值为0到20000的整数。当scaling_resource_type为SCALING_GROUP时，size和instance_percentage参数均无配置，则size默认为1。当scaling_resource_type为BANDWIDTH时，不支持配置instance_percentage参数。
  --interval_alarm_actions.[N].size
    optional    integer    body    操作大小，取值范围为0到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size为实例个数,取值范围为0-300的整数，默认为1。当scaling_resource_type为BANDWIDTH时，size表示带宽大小，单位为Mbit/s，取值范围为1到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size和percentage参数只能选其中一个进行配置。
  --interval_alarm_actions.[N].upper_bound
    optional    number    body    -
  --scaling_policy_action.limits
    optional    integer    body    操作限制。当scaling_resource_type为BANDWIDTH，且operation不为SET时，limits参数生效，单位为Mbit/s。此时，当operation为ADD时，limits表示带宽可调整的上限；当operation为REDUCE时，limits表示带宽可调整的下限。
  --scaling_policy_action.operation
    optional    string    body    操作选项，默认为ADD。
    当scaling_resource_type为SCALING_GROUP，支持如下操作：
    - ADD：增加
    - REMOVE/REDUCE：减少
    - SET：设置为
    当scaling_resource_type为BANDWIDTH，支持如下操作：
    - ADD：增加
    - REDUCE：减少
    - SET：设置为
  --scaling_policy_action.percentage
    optional    integer    body    操作百分比，取值为0到20000的整数。当scaling_resource_type为SCALING_GROUP时，size和instance_percentage参数均无配置，则size默认为1。当scaling_resource_type为BANDWIDTH时，不支持配置instance_percentage参数。
  --scaling_policy_action.size
    optional    integer    body    操作大小，取值范围为0到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size为实例个数,取值范围为0-300的整数，默认为1。当scaling_resource_type为BANDWIDTH时，size表示带宽大小，单位为Mbit/s，取值范围为1到300的整数，默认为1。当scaling_resource_type为SCALING_GROUP时，size和percentage参数只能选其中一个进行配置。
  --scaling_policy_name
    optional    string    body    策略名称（1-64）字符，可以用中文、字母、数字、下划线、中划线的组合。
  --scaling_policy_type
    optional    string    body    策略类型。告警策略：ALARM（与alarm_id对应）；定时策略：SCHEDULED（与scheduled_policy对应）；周期策略：RECURRENCE（与scheduled_policy对应）
  --scaling_resource_id
    optional    string    body    伸缩资源ID，伸缩组唯一标识或带宽唯一标识。如果scaling_resource_type为SCALING_GROUP，对应伸缩组唯一标识。如果scaling_resource_type为BANDWIDTH，对应带宽唯一标识。
  --scaling_resource_type
    optional    string    body    伸缩资源类型。伸缩组：SCALING_GROUP。带宽：BANDWIDTH。
  --scheduled_policy.end_time
    optional    string    body    周期策略重复执行结束时间，遵循UTC时间，scaling_policy_type为RECURRENCE时该项必选。当为周期类型策略时，不得早于当前时间和开始时间。格式为：YYYY-MM-DDThh：mmZ
  --scheduled_policy.launch_time
    optional    string    body    触发时间，遵循UTC时间。如果scaling_policy_type为SCHEDULED，则格式为：YYYY-MM-DDThh:mmZ。如果scaling_policy_type为RECURRENCE，则格式为：hh:mm。
  --scheduled_policy.recurrence_type
    optional    string    body    周期触发类型，scaling_policy_type为RECURRENCE时该项必选。Daily：每天执行一次。Weekly：每周指定天执行一次。Monthly：每月指定天执行一次。
  --scheduled_policy.recurrence_value
    optional    string    body    周期触发任务数值，scaling_policy_type为RECURRENCE时该项必选。类型为Daily时，该字段为null，表示每天执行类型为Weekly时，该字段取值范围为1-7，1表示星期日，以此类推，以”,”分割，例如：1,3,5。类型为Monthly时，该字段取值范围为1-31，分别表示每月的日期，以“,”分割，例如：1,10,13,28。说明：- 当recurrence_type类型为Daily时，recurrence_value参数不生效。
  --scheduled_policy.start_time
    optional    string    body    周期策略重复执行开始时间，遵循UTC时间。默认为当前时间，格式为：YYYY-MM-DDThh：mZ
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AS UpdateScalingV2Policy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS UpdateScalingV2Policy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_id": "string",
    "cool_down_time": 900,
    "description": "string",
    "interval_alarm_actions": [
      {
        "limits": 0,
        "lower_bound": 0,
        "operation": "string",
        "percentage": 0,
        "size": 0,
        "upper_bound": 0
      }
    ],
    "scaling_policy_action": {
      "limits": 10,
      "operation": "ADD",
      "percentage": 0,
      "size": 1
    },
    "scaling_policy_name": "hth_aspolicy_1\"",
    "scaling_policy_type": "ALARM",
    "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
    "scaling_resource_type": "BANDWIDTH",
    "scheduled_policy": {
      "end_time": "string",
      "launch_time": "string",
      "recurrence_type": "Daily",
      "recurrence_value": "string",
      "start_time": "string"
    }
  },
  "path": {
    "project_id": "value",
    "scaling_policy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS UpdateScalingV2Policy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scaling_policy_id
    string    伸缩策略ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scaling_policy_id": "0h327883-324n-4dzd-9c61-68d03ee191dd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
