# UpdateServerlessScalingPolicy

设置Serverless自定义扩容策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/serverless/scaling-policy`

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
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --custom_scaling_config.enlarge_scene.conditions.[N].condition_id
    optional    string    body    **参数描述**:
    
    变配条件名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字和中划线组成，且长度不超过32个字符，不能为空。
    
    **默认取值**：
    
    不涉及。
  --custom_scaling_config.enlarge_scene.conditions.[N].duration
    optional    integer    body    **参数描述**：
    
    持续时间，单位是毫秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    2000-5000。
    
    **默认取值**：
    
    不涉及。
  --custom_scaling_config.enlarge_scene.conditions.[N].interval
    optional    integer    body    **参数解释**:
    
    间隔时间，单位是毫秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1000-5000。
    
    **默认取值**：
    
    不涉及。
  --custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].compare_mode
    optional    string    body    **参数描述**：
    
    比较模式。
    
    **约束限制**：
    
    不涉及。。
    
    **取值范围**：
    
    GT：大于。
    
    **默认取值**：
    
    不涉及。
  --custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_name
    optional    string    body    **参数描述**:
    
    指标名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - cpuTotalUsage：CPU使用率。
    - memoryTotalUsage：内存使用率。
    
    **默认取值**：
    
    不涉及。
  --custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_value
    optional    integer    body    **参数描述**：
    
    指标变配阈值。
    
    **约束限制**：
    
    取值为百分比的10000倍，比如50%对应的参数值为5000。
    
    **取值范围**：
    
    6000-8000。
    
    **默认取值**：
    
    不涉及。
  --enlarge_step_size
    optional    string    body    **参数描述**：
    
    自定义扩容步长。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    2-算力上限的一半。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateServerlessScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateServerlessScalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_scaling_config": {
      "enlarge_scene": {
        "conditions": [
          {
            "condition_id": "value",
            "duration": 1,
            "interval": 1,
            "metric_conditions": [
              {
                "compare_mode": "value",
                "metric_name": "value",
                "metric_value": 1
              }
            ]
          }
        ]
      }
    },
    "enlarge_step_size": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateServerlessScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
