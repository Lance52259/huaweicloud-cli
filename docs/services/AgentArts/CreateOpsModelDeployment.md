# CreateOpsModelDeployment

本接口用于将模型产物发布为在线推理服务，需指定底层ModelArts资源（资源池、规格、实例数）与鉴权配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/model-deployments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_name
    required    string    body    **参数解释：**
    委托名称，赋予服务访问用户资源的权限，在AgentArts平台智能体优化功能中，部署并接入模型时所填写的委托名称。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    具有ModelArts部署权限的IAM委托名称。
    
    **默认取值：**
    无
  --ma_instance_count
    required    integer    body    **参数解释：**
    ModelArts实例数，单位：个。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    大于等于1的正整数。
    
    **默认取值：**
    无
  --ma_instance_flavor
    required    string    body    **参数解释：**
    AgentArts平台智能体优化功能中，在部署并接入模型页面，按F12通过开发者工具可查看资源池的规格信息。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    ModelArts支持的计算实例规格字符串。
    
    **默认取值：**
    无
  --ma_pool_type
    required    string    body    **参数解释：**
    ModelArts资源池类型。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    public（公共资源池）或 dedicated（专属资源池）等支持的类型字符串。
    
    **默认取值：**
    无
  --model_name
    required    string    body    **参数解释：**
    模型名称。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    部署模型的名称字符串，默认与模型优化任务训练完成后，产出的模型快照名称一致。
    
    **默认取值：**
    无
  --model_service_name
    required    string    body    **参数解释：**
    模型服务名称。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    可自定义，长度1-64个字符的字符串。
    
    **默认取值：**
    无
  --product_id
    required    string    body    **参数解释：**
    模型优化任务产物ID，获取方法请参见查询模型优化任务产物列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    真实存在的产物ID字符串。
    
    **默认取值：**
    无
  --secret_name
    required    string    body    **参数解释：**
    认证凭据名称，在AgentArts平台智能体优化功能中，部署并接入模型时所填写的认证凭据名称。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    真实存在的凭据名称字符串。
    
    **默认取值：**
    无
  --ma_pool_id
    optional    string    body    **参数解释：**
    ModelArts资源池ID。在AgentArts平台智能体优化功能中，在部署并接入模型页面，按F12通过开发者工具可查看资源池的规格信息。
    
    **约束限制：**
    ma_pool_type为专属资源池时必填。
    
    **取值范围：**
    真实存在的资源池ID字符串。
    
    **默认取值：**
    无
```

## 请求示例

1. 执行 `hcloud AgentArts CreateOpsModelDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateOpsModelDeployment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "ma_instance_count": 1,
    "ma_instance_flavor": "value",
    "ma_pool_id": "value",
    "ma_pool_type": "value",
    "model_name": "value",
    "model_service_name": "value",
    "product_id": "value",
    "secret_name": "value"
  }
}
```

```bash
hcloud AgentArts CreateOpsModelDeployment --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
