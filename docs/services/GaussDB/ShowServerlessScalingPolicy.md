# ShowServerlessScalingPolicy

查询Serverless自定义扩容策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/scaling-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构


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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
