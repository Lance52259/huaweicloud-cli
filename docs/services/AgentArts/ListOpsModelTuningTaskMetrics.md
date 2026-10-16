# ListOpsModelTuningTaskMetrics

本接口用于拉取训练过程中产生的核心评估指标数据，通常按迭代步数（Step/Epoch）时序返回。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/model-tuning-tasks/{{task_id}}/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    模型优化任务ID，标识任务的唯一标识符。获取方法请参考查询模型优化任务列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    32位ID字符串。
    
    **默认取值：**
    无
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListOpsModelTuningTaskMetrics --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足条件的指标记录总数，用于计算分页总页数，单位：条。
    
    **取值范围：**
    大于等于0的整数。
  metrics.[N].step
    integer    **参数解释：**
    训练迭代步数，单位：step。
    
    **取值范围：**
    大于等于0的整数。
  metrics.[N].reward_value
    number    **参数解释：**
    在该步数下计算得出的奖励值，反映模型生成结果的质量。
    
    **取值范围：**
    浮点数。
  metrics.[N].eval_reward_value
    number    **参数解释：**
    在该步数下计算得出验证集上的奖励值，反映模型生成结果的质量。
    
    **取值范围：**
    浮点数。
  metrics.[N].time_consume
    number    **参数解释：**
    该步数的耗时时长，单位：秒。
    
    **取值范围**：
    大于等于0的浮点数。
  metrics.[N].response_length
    number    **参数解释：**
    模型在该步数生成的平均响应长度，单位：token。
    
    **取值范围：**
    大于等于0的浮点数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "response_length": 1000,
      "reward_value": 1,
      "step": 1
    },
    {
      "response_length": 30,
      "reward_value": 1.2,
      "step": 2
    }
  ],
  "total": 1000
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
