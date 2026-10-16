# CreateAutoScalingPolicy

创建弹性伸缩策略。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。
  --node_group_name
    required    string    body    节点组名称。必填参数。如果resource_pool_name为default，则创建节点组维度的弹性伸缩策略。如果resource_pool_name不为default，则在该节点组下创建对应资源池维度的策略。
  --resource_pool_name
    required    string    body    资源池名称。必填参数。当集群版本不支持按指定资源池进行弹性伸缩时，需要填写为default资源池。不为default时删除指定资源池维度的弹性伸缩策略。
  --auto_scaling_policy.auto_scaling_enable
    optional    boolean    body    当前自动伸缩规则是否开启。
  --auto_scaling_policy.max_capacity
    optional    integer    body    指定该节点组的最大节点数。
    取值范围：[0～500]
  --auto_scaling_policy.min_capacity
    optional    integer    body    指定该节点组的最小保留节点数。
    取值范围：[0～500]
  --auto_scaling_policy.resources_plans.[N].effective_days.[N]
    optional    array<string>    body    枚举值：
    - MONDAY: 星期一
    - TUESDAY: 星期二
    - WEDNESDAY: 星期三
    - THURSDAY: 星期四
    - FRIDAY: 星期五
    - SATURDAY: 星期六
    - SUNDAY: 星期日
  --auto_scaling_policy.resources_plans.[N].end_time
    optional    string    body    资源计划的结束时间，格式与“start_time”相同，不早于start_time表示的时间，且与start_time间隔不小于30min。
  --auto_scaling_policy.resources_plans.[N].max_capacity
    optional    integer    body    资源计划内该节点组的最大保留节点数。
    取值范围：[0～500]
  --auto_scaling_policy.resources_plans.[N].min_capacity
    optional    integer    body    资源计划内该节点组的最小保留节点数。
    取值范围：[0～500]
  --auto_scaling_policy.resources_plans.[N].period_type
    optional    string    body    资源计划的周期类型，当前只允许以下类型：
    
    daily
  --auto_scaling_policy.resources_plans.[N].start_time
    optional    string    body    资源计划的起始时间，格式为“hour:minute”，表示时间在0:00-23:59之间。
  --auto_scaling_policy.rules.[N].adjustment_type
    optional    string    body    弹性伸缩规则的调整类型，只允许以下类型：
    枚举值：
    - scale_out：扩容
    - scale_in：缩容
  --auto_scaling_policy.rules.[N].cool_down_minutes
    optional    integer    body    触发弹性伸缩规则后，该集群处于冷却状态（不再执行弹性伸缩操作）的时长，单位为分钟。
    取值范围[0～10080]，10080为一周的分钟数。
  --auto_scaling_policy.rules.[N].description
    optional    string    body    弹性伸缩规则的说明。
    最大长度为1024字符。
  --auto_scaling_policy.rules.[N].name
    optional    string    body    弹性伸缩规则的名称。
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    在一个节点组范围内，不允许重名。
  --auto_scaling_policy.rules.[N].scaling_adjustment
    optional    integer    body    单次调整集群节点的个数。
    取值范围[1～100]
  --auto_scaling_policy.rules.[N].trigger.comparison_operator
    optional    string    body    指标判断逻辑运算符，包括：
    - LT：小于
    - GT：大于
    - LTOE：小于等于
    - GTOE：大于等于
  --auto_scaling_policy.rules.[N].trigger.evaluation_periods
    optional    integer    body    判断连续满足指标阈值的周期数(一个周期为5分钟)。
    取值范围[1～288]
  --auto_scaling_policy.rules.[N].trigger.metric_name
    optional    string    body    指标名称。 该触发条件会依据该名称对应指标的值来进行判断。 最大长度为64个字符。
  --auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    指标阈值。
    
    触发该条件的指标阈值，只允许输入整数或者带两位小数的数。
  --auto_scaling_policy.tags.[N].key
    optional    string    body    键。
    - 最大长度36个unicode字符，不能为空字符串。
    - 标签的key值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
    - 同一资源的key值不能重复。
  --auto_scaling_policy.tags.[N].value
    optional    string    body    值。
    - 最大长度43个unicode字符，可以为空字符串。
    - 标签的value值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
```

## 请求示例

1. 执行 `hcloud MRS CreateAutoScalingPolicy/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS CreateAutoScalingPolicy/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_scaling_policy": {
      "auto_scaling_enable": true,
      "max_capacity": 1,
      "min_capacity": 1,
      "resources_plans": [
        {
          "effective_days": [
            {}
          ],
          "end_time": "value",
          "max_capacity": 1,
          "min_capacity": 1,
          "period_type": "value",
          "start_time": "value"
        }
      ],
      "rules": [
        {
          "adjustment_type": "value",
          "cool_down_minutes": 1,
          "description": "value",
          "name": "value",
          "scaling_adjustment": 1,
          "trigger": {
            "comparison_operator": "value",
            "evaluation_periods": 1,
            "metric_name": "value",
            "metric_value": "value"
          }
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "node_group_name": "value",
    "resource_pool_name": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS CreateAutoScalingPolicy/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
