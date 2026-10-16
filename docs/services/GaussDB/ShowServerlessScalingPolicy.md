# ShowServerlessScalingPolicy

查询Serverless自定义扩容策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/scaling-policy`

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
```

## 请求示例

```bash
hcloud GaussDB ShowServerlessScalingPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enlarge_step_size
    string    **参数描述**：
    
    自定义扩容步长。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    2-算力上限的一半。
    
    **默认取值**：
    
    不涉及。
  custom_scaling_config.enlarge_scene.conditions.[N].condition_id
    string    **参数描述**:
    
    变配条件名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字和中划线组成，且长度不超过32个字符，不能为空。
    
    **默认取值**：
    
    不涉及。
  custom_scaling_config.enlarge_scene.conditions.[N].duration
    integer    **参数描述**：
    
    持续时间，单位是毫秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    2000-5000。
    
    **默认取值**：
    
    不涉及。
  custom_scaling_config.enlarge_scene.conditions.[N].interval
    integer    **参数解释**:
    
    间隔时间，单位是毫秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1000-5000。
    
    **默认取值**：
    
    不涉及。
  custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_name
    string    **参数描述**:
    
    指标名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - cpuTotalUsage：CPU使用率。
    - memoryTotalUsage：内存使用率。
    
    **默认取值**：
    
    不涉及。
  custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_value
    integer    **参数描述**：
    
    指标变配阈值。
    
    **约束限制**：
    
    取值为百分比的10000倍，比如50%对应的参数值为5000。
    
    **取值范围**：
    
    6000-8000。
    
    **默认取值**：
    
    不涉及。
  custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].compare_mode
    string    **参数描述**：
    
    比较模式。
    
    **约束限制**：
    
    不涉及。。
    
    **取值范围**：
    
    GT：大于。
    
    **默认取值**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "custom_scaling_config": {
    "enlarge_scene": {
      "conditions": [
        {
          "condition_id": "enlarge-custom-01",
          "duration": 3000,
          "interval": 1000,
          "metric_conditions": [
            {
              "compare_mode": "GT",
              "metric_name": "cpuTotalUsage",
              "metric_value": 8000
            }
          ]
        },
        {
          "condition_id": "enlarge-custom-02",
          "duration": 5000,
          "interval": 2000,
          "metric_conditions": [
            {
              "compare_mode": "GT",
              "metric_name": "cpuTotalUsage",
              "metric_value": 6000
            }
          ]
        },
        {
          "condition_id": "enlarge-custom-03",
          "duration": 3000,
          "interval": 2000,
          "metric_conditions": [
            {
              "compare_mode": "GT",
              "metric_name": "memoryTotalUsage",
              "metric_value": 8000
            }
          ]
        }
      ]
    }
  },
  "enlarge_step_size": "2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
