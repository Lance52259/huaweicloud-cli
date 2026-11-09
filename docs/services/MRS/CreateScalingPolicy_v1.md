# CreateScalingPolicy

对弹性伸缩规则进行编辑。

在创建集群并执行作业接口中也可以创建弹性伸缩规则。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --auto_scaling_policy.auto_scaling_enable
    required    boolean    body    当前自动伸缩规则是否开启。
  --auto_scaling_policy.max_capacity
    required    integer    body    指定该节点组的最大节点数。
    
    取值范围：[0～500]
  --auto_scaling_policy.min_capacity
    required    integer    body    指定该节点组的最小保留节点数。
    
    取值范围：[0～500]
  --node_group
    required    string    body    弹性伸缩规则适用的节点类型，当前只支持task节点。
  --auto_scaling_policy.exec_scripts.[N].action_stage
    optional    string    body    脚本执行时机。
    
    枚举值：
    - before_scale_out：扩容前
    - before_scale_in：缩容前
    - after_scale_out：扩容后
    - after_scale_in：缩容后
  --auto_scaling_policy.exec_scripts.[N].active_master
    optional    boolean    body    自定义自动化脚本是否只运行在主Master节点上。
    
    缺省值为false，表示自定义自动化脚本可运行在所有Master节点上。
  --auto_scaling_policy.exec_scripts.[N].fail_action
    optional    string    body    自自定义自动化脚本执行失败后，是否继续执行后续脚本和创建集群。
    
    说明：
    
    - 建议您在调试阶段设置为“continue”，无论此自定义自动化脚本是否执行成功，则集群都能继续安装和启动。
    
    - 由于缩容成功无法回滚，因此缩容后执行的脚本“fail_action”必须设置为“continue”。
    
    枚举值：
    - continue：继续执行后续脚本。
    - errorout：终止操作。
  --auto_scaling_policy.exec_scripts.[N].name
    optional    string    body    弹性伸缩自定义自动化脚本的名称，同一个集群的自定义自动化脚本名称不允许相同。
    
    只能由数字、英文字符、空格、中划线和下划线组成，且不能以空格开头。
    
    可输入的字符串长度为1～64个字符。
  --auto_scaling_policy.exec_scripts.[N].nodes.[N]
    optional    array<string>    body    自定义自动化脚本所执行的节点组名称（非自定义集群也可使用节点类型，包含Master、Core和Task三种类型）。
  --auto_scaling_policy.exec_scripts.[N].parameters
    optional    string    body    自定义自动化脚本参数。
    
    多个参数间用空格隔开。
    可以传入以下系统预定义参数：
    - ${mrs_scale_node_num}：扩缩容节点数
    - ${mrs_scale_type}：扩缩容类型，扩容为scale_out，缩容为scale_in
    - ${mrs_scale_node_hostnames}：扩缩容的节点主机名称
    - ${mrs_scale_node_ips}：扩缩容的节点IP
    - ${mrs_scale_rule_name}：触发扩缩容的规则名
    
    
    其他用户自定义参数使用方式与普通shell脚本相同，多个参数中间用空格隔开。
  --auto_scaling_policy.exec_scripts.[N].uri
    optional    string    body    自定义自动化脚本的路径。设置为OBS桶的路径或虚拟机本地的路径。
    
    - OBS桶的路径：直接手动输入脚本路径。示例：s3a://XXX/scale.sh
    
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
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
    optional    string    body    指标名称。
    
    该触发条件会依据该名称对应指标的值来进行判断。
    
    最大长度为64个字符。
  --auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    指标阈值。
    
    触发该条件的指标阈值，只允许输入整数或者带两位小数的数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MRS CreateScalingPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS CreateScalingPolicy/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_scaling_policy": {
      "auto_scaling_enable": true,
      "exec_scripts": [
        {
          "action_stage": "before_scale_out",
          "active_master": true,
          "fail_action": "continue",
          "name": "string",
          "nodes": [
            {}
          ],
          "parameters": "string",
          "uri": "string"
        }
      ],
      "max_capacity": 0,
      "min_capacity": 0,
      "resources_plans": [
        {
          "end_time": "string",
          "max_capacity": 0,
          "min_capacity": 0,
          "period_type": "string",
          "start_time": "string"
        }
      ],
      "rules": [
        {
          "adjustment_type": "scale_out",
          "cool_down_minutes": 0,
          "description": "string",
          "name": "string",
          "scaling_adjustment": 0,
          "trigger": {
            "comparison_operator": "string",
            "evaluation_periods": 0,
            "metric_name": "string",
            "metric_value": "string"
          }
        }
      ]
    },
    "node_group": "task_node_default_group"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS CreateScalingPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    操作结果。 - succeeded：操作成功 - 操作失败时返回的错误码信息如[错误码](https://support.huaweicloud.com/api-mrs/ErrorCode.html)所示。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
