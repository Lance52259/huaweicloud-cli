# ShowOpsModelDeployment

本接口用于精确获取某个指定部署任务的全景元数据。与列表查询相比，它无需复杂过滤，直接通过唯一的 deployment_id 命中目标，返回包括绑定的智能体信息、上下游服务ID、最新运行状态以及最终生成的推理API调用地址等核心字段。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/model-deployments/{{deployment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --deployment_id
    required    string    path    **参数解释：**
    模型部署任务ID，获取方法请参见查询模型部署列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    真实存在的部署ID字符串。
    
    **默认取值：**
    无
```

## 请求示例

```bash
hcloud AgentArts ShowOpsModelDeployment --cli-profile=profileName --deployment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    部署任务ID，标识部署任务的唯一标识符。
    
    **取值范围：**
    UUID格式字符串。
  task_id
    string    **参数解释：**
    关联的模型优化任务ID。
    
    **取值范围：**
    任务ID字符串。
  product_id
    string    **参数解释：**
    模型优化任务产物ID。
    
    **取值范围：**
    产物ID字符串。
  task_name
    string    **参数解释：**
    模型优化任务名称。
    
    **取值范围：**
    任务名称字符串。
  agent.type
    string    **参数解释：**
    智能体类型，区分优化目标是单智能体还是工作流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    单智能体agent，工作流workflow。
    
    **默认取值：**
    无
  agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  agent.version
    string    **参数解释：**
    智能体版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    版本号字符串。
    
    **默认取值：**
    latest
  agent.node_type
    string    **参数解释：**
    工作流节点类型，仅当type为workflow时有效，指定优化工作流中的哪类节点。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    意图识别intent_detection，大模型llm。
    
    **默认取值：**
    无
  agent.node_id
    string    **参数解释：**
    工作流节点ID，对应工作流中特定节点的唯一标识。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的工作流需要是“已提交”状态。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    有效节点标识符字符串。
    
    **默认取值：**
    无
  model_name
    string    **参数解释：**
    被调优的模型名称。
    
    **取值范围：**
    模型名称字符串。
  ma_service_id
    string    **参数解释：**
    ModelArts服务ID，关联底层ModelArts平台的服务实例。
    
    **取值范围：**
    ModelArts侧的服务ID字符串。
  model_provider_id
    string    **参数解释：**
    模型提供商ID，标识模型来源的服务商。
    
    **取值范围：**
    提供商标识字符串。
  model_service_id
    string    **参数解释：**
    模型服务ID，本平台生成的服务唯一标识。
    
    **取值范围：**
    模型服务唯一标识字符串。
  model_service_name
    string    **参数解释：**
    模型服务名称。
    
    **取值范围：**
    模型服务显示名称
  api_url
    string    **参数解释：**
    部署服务API地址。
    
    **取值范围：**
    合法的URL字符串。
  status
    string    **参数解释：**
    部署服务状态。
    
    **取值范围：**
    deploying：部署中，running：运行中，stopping：停止中，stopped：已停止，starting：启动中，fail：部署失败，deleting：删除中，access_fail：接入失败。
  created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  fail_reason
    string    **参数解释：**
    部署错误信息。
    
    **取值范围：**
    无。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent": {
    "id": "xxxx",
    "type": "agent"
  },
  "id": "xxx",
  "model_name": "qwen3_8b",
  "model_service_id": "xxx",
  "model_service_name": "千问",
  "task_id": "xxx",
  "task_name": "eval-task"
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
