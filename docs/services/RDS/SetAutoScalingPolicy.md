# SetAutoScalingPolicy

修改自动变配的策略，包括自动升配和降配。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --status
    required    string    body    **参数解释**：
    
    是否开启自动变配。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON：开启自动变配
    - OFF：关闭自动变配
    
    **默认取值**：
    
    不涉及。
  --enlarge_threshold
    optional    integer    body    **参数解释**：
    
    自动升配触发阈值，单位百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    50-100
    
    **默认取值**：
    
    不涉及。
  --max_flavor
    optional    string    body    **参数解释**：
    
    最大变配规格上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --min_flavor
    optional    string    body    **参数解释**：
    
    最小变配规格下限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --monitor_cycle
    optional    integer    body    **参数解释**：
    
    观察窗口，单位秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    300-1800
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.max_read_only_count
    optional    string    body    **参数解释**：
    
    只读最大节点数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.min_read_only_count
    optional    string    body    **参数解释**：
    
    只读最小节点数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_enlarge_enabled
    optional    string    body    **参数解释**：
    
    只读扩容开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON：开启
    - OFF：关闭
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_enlarge_threshold
    optional    string    body    **参数解释**：
    
    只读扩容阈值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_flavor
    optional    string    body    **参数解释**：
    
    扩容新增只读规格。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_monitor_cycle
    optional    string    body    **参数解释**：
    
    观测窗口时间，单位秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 120
    - 300
    - 600
    - 900
    - 1800
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_reduce_enabled
    optional    string    body    **参数解释**：
    
    只读缩容开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON：开启
    - OFF：关闭
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_reduce_threshold
    optional    string    body    **参数解释**：
    
    只读缩容阈值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --read_only_scaling_strategy.read_only_silence_cycle
    optional    string    body    **参数解释**：
    
    静默期，单位秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 300
    - 600
    - 1800
    - 3600
    - 7200
    - 10800
    - 86400
    - 604800
    
    **默认取值**：
    
    不涉及。
  --reduce_enabled
    optional    string    body    **参数解释**：
    
    自动降配状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON：自动降配开启
    - OFF：自动降配关闭
    
    **默认取值**：
    
    不涉及。
  --reduce_threshold
    optional    integer    body    **参数解释**：
    
    自动降配触发阈值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    10-30
    
    **默认取值**：
    
    不涉及。
  --silence_cycle
    optional    integer    body    **参数解释**：
    
    静默期，单位秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    300-604800
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud RDS SetAutoScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetAutoScalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enlarge_threshold": 1,
    "max_flavor": "value",
    "min_flavor": "value",
    "monitor_cycle": 1,
    "read_only_scaling_strategy": {
      "max_read_only_count": "value",
      "min_read_only_count": "value",
      "read_only_enlarge_enabled": "value",
      "read_only_enlarge_threshold": "value",
      "read_only_flavor": "value",
      "read_only_monitor_cycle": "value",
      "read_only_reduce_enabled": "value",
      "read_only_reduce_threshold": "value",
      "read_only_silence_cycle": "value"
    },
    "reduce_enabled": "value",
    "reduce_threshold": 1,
    "silence_cycle": 1,
    "status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**：
    
    实例ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  status
    string    **参数解释**：
    
    是否开启自动变配。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON：开启自动变配
    - OFF：关闭自动变配
    
    **默认取值**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
