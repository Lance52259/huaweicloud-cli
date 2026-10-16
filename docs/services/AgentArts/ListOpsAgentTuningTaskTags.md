# ListOpsAgentTuningTaskTags

查询智能体优化任务标签列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/agent-tuning-tasks/{{agent_tuning_task_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_tuning_task_id
    required    string    path    **参数解释：**
    智能体优化任务ID，标识任务的唯一标识符。获取方法请参考查询智能体优化任务列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    32位ID字符串。
    
    **默认取值：**
    无
```

## 请求示例

```bash
hcloud AgentArts ListOpsAgentTuningTaskTags --cli-profile=profileName --agent_tuning_task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  tags.[N].value
    string    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.07000101",
      "error_msg": "模型优化任务已存在"
    }
  ],
  "encoded_authorization_message": "encoded_authorization_message",
  "error_code": "AgentArts.07000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 429）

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
