# ShowAutoScalingPolicy

查看指定集群的所有的弹性伸缩策略信息。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
```

## 请求示例

```bash
hcloud MRS ShowAutoScalingPolicy/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].node_group_name
    string    节点组名称。必填参数。如果resource_pool_name为default，则创建节点组维度的弹性伸缩策略。如果resource_pool_name不为default，则在该节点组下创建对应资源池维度的策略。
  [N].resource_pool_name
    string    资源池名称。必填参数。当集群版本不支持按指定资源池进行弹性伸缩时，需要填写为default资源池。不为default时删除指定资源池维度的弹性伸缩策略。
  [N].auto_scaling_policy.auto_scaling_enable
    boolean    当前自动伸缩规则是否开启。
  [N].auto_scaling_policy.min_capacity
    integer    指定该节点组的最小保留节点数。
    取值范围：[0～500]
  [N].auto_scaling_policy.max_capacity
    integer    指定该节点组的最大节点数。
    取值范围：[0～500]
  [N].auto_scaling_policy.resources_plans.[N].period_type
    string    资源计划的周期类型，当前只允许以下类型：
    
    daily
  [N].auto_scaling_policy.resources_plans.[N].start_time
    string    资源计划的起始时间，格式为“hour:minute”，表示时间在0:00-23:59之间。
  [N].auto_scaling_policy.resources_plans.[N].end_time
    string    资源计划的结束时间，格式与“start_time”相同，不早于start_time表示的时间，且与start_time间隔不小于30min。
  [N].auto_scaling_policy.resources_plans.[N].min_capacity
    integer    资源计划内该节点组的最小保留节点数。
    取值范围：[0～500]
  [N].auto_scaling_policy.resources_plans.[N].max_capacity
    integer    资源计划内该节点组的最大保留节点数。
    取值范围：[0～500]
  [N].auto_scaling_policy.resources_plans.[N].effective_days.[N]
    array<string>    枚举值：
    - MONDAY: 星期一
    - TUESDAY: 星期二
    - WEDNESDAY: 星期三
    - THURSDAY: 星期四
    - FRIDAY: 星期五
    - SATURDAY: 星期六
    - SUNDAY: 星期日
  [N].auto_scaling_policy.rules.[N].name
    string    弹性伸缩规则的名称。
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    在一个节点组范围内，不允许重名。
  [N].auto_scaling_policy.rules.[N].description
    string    弹性伸缩规则的说明。
    最大长度为1024字符。
  [N].auto_scaling_policy.rules.[N].adjustment_type
    string    弹性伸缩规则的调整类型，只允许以下类型：
    枚举值：
    - scale_out：扩容
    - scale_in：缩容
  [N].auto_scaling_policy.rules.[N].cool_down_minutes
    integer    触发弹性伸缩规则后，该集群处于冷却状态（不再执行弹性伸缩操作）的时长，单位为分钟。
    取值范围[0～10080]，10080为一周的分钟数。
  [N].auto_scaling_policy.rules.[N].scaling_adjustment
    integer    单次调整集群节点的个数。
    取值范围[1～100]
  [N].auto_scaling_policy.rules.[N].trigger.metric_name
    string    指标名称。 该触发条件会依据该名称对应指标的值来进行判断。 最大长度为64个字符。
  [N].auto_scaling_policy.rules.[N].trigger.metric_value
    string    指标阈值。
    
    触发该条件的指标阈值，只允许输入整数或者带两位小数的数。
  [N].auto_scaling_policy.rules.[N].trigger.comparison_operator
    string    指标判断逻辑运算符，包括：
    - LT：小于
    - GT：大于
    - LTOE：小于等于
    - GTOE：大于等于
  [N].auto_scaling_policy.rules.[N].trigger.evaluation_periods
    integer    判断连续满足指标阈值的周期数(一个周期为5分钟)。
    取值范围[1～288]
  [N].auto_scaling_policy.tags.[N].key
    string    键。
    - 最大长度36个unicode字符，不能为空字符串。
    - 标签的key值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
    - 同一资源的key值不能重复。
  [N].auto_scaling_policy.tags.[N].value
    string    值。
    - 最大长度43个unicode字符，可以为空字符串。
    - 标签的value值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "auto_scaling_policy": {
      "auto_scaling_enable": true,
      "max_capacity": 1,
      "min_capacity": 0,
      "resources_plans": [
        {
          "effective_days": [
            "SUNDAY"
          ],
          "end_time": "13:00",
          "max_capacity": 3,
          "min_capacity": 2,
          "period_type": "daily",
          "start_time": "12:00"
        }
      ],
      "rules": [
        {
          "adjustment_type": "scale_out",
          "cool_down_minutes": 5,
          "description": "",
          "name": "default-expand-1",
          "scaling_adjustment": 1,
          "trigger": {
            "comparison_operator": "GTOE",
            "evaluation_periods": 1,
            "metric_name": "YARNAppRunning",
            "metric_value": 100
          }
        }
      ]
    },
    "node_group_name": "task_node_analysis_group",
    "resource_pool_name": "default"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
