# UpdateInstanceBandwidthAutoScalingPolicy

更新实例带宽弹性伸缩策略。暂不支持实例带宽自动回缩。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/autoscaling-policy/bandwidth`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --bandwidth_usage_upper_threshold
    required    integer    body    触发带宽自动扩展的带宽平均使用率阈值，单位：百分比。支持的取值：50、60、70、80、90、95。
  --scale_out_cooldown
    required    integer    body    带宽扩展操作的静默时间（两次带宽扩展操作之间的最小间隔时间），单位：秒。
    默认值：0。取值范围：0~86400。
  --window_size
    required    integer    body    带宽弹性的观测窗口，单位：分钟。支持的取值：1、5、10、15、30。
  --bandwidth_usage_lower_threshold
    optional    integer    body    触发带宽自动回缩的带宽平均使用率阈值，单位：百分比。支持的取值：10、20、30。该参数暂未启用。
  --scale_in_cooldown
    optional    integer    body    带宽回缩操作的静默时间（两次带宽回缩操作之间的最小间隔时间），单位：秒。该参数暂未启用。
    默认值：300。取值范围：0~86400。
  --scale_in_enabled
    optional    boolean    body    是否启用带宽自动回缩。默认值：false。该参数暂未启用。
```

## 请求示例

1. 执行 `hcloud DCS UpdateInstanceBandwidthAutoScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateInstanceBandwidthAutoScalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_usage_lower_threshold": 1,
    "bandwidth_usage_upper_threshold": 1,
    "scale_in_cooldown": 1,
    "scale_in_enabled": true,
    "scale_out_cooldown": 1,
    "window_size": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateInstanceBandwidthAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  window_size
    integer    带宽弹性的观测窗口，单位：分钟。支持的取值：1、5、10、15、30。
  bandwidth_usage_upper_threshold
    integer    触发带宽自动扩展的带宽平均使用率阈值，单位：百分比。支持的取值：50、60、70、80、90、95。
  scale_out_cooldown
    integer    带宽扩展操作的静默时间（两次带宽扩展操作之间的最小间隔时间），单位：秒。
    默认值：0。取值范围：0~86400。
  scale_in_enabled
    boolean    是否启用带宽自动回缩。默认值：false。该参数暂未启用。
  bandwidth_usage_lower_threshold
    integer    触发带宽自动回缩的带宽平均使用率阈值，单位：百分比。支持的取值：10、20、30。该参数暂未启用。
  scale_in_cooldown
    integer    带宽回缩操作的静默时间（两次带宽回缩操作之间的最小间隔时间），单位：秒。该参数暂未启用。
    默认值：300。取值范围：0~86400。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_usage_lower_threshold": 30,
  "bandwidth_usage_upper_threshold": 70,
  "scale_in_cooldown": 300,
  "scale_in_enabled": true,
  "scale_out_cooldown": 0,
  "window_size": 5
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4063",
  "error_msg": "Invalid window_size parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
