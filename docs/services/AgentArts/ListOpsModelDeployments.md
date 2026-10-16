# ListOpsModelDeployments

本接口用于分页查询当前租户下的模型部署任务列表，支持按任务ID、状态、名称等多维度过滤，并返回全局状态统计。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/model-deployments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --model_name
    optional    string    query    **参数解释：**
    模型名称。
    
    **约束限制：**
    选填参数，支持模糊匹配。
    
    **取值范围：**
    模型名称字符串。
    
    **默认取值：**
    无
  --model_service_name
    optional    string    query    **参数解释：**
    模型服务名称。
    
    **约束限制：**
    选填参数，支持模糊匹配。
    
    **取值范围：**
    模型服务名称字符串。
    
    **默认取值：**
    无
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --status
    optional    string    query    **参数解释：**
    部署状态，用于根据状态筛选任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    deploying：部署中，running：运行中，stopping：停止中，stopped：已停止，starting：启动中，fail：部署失败，deleting：删除中，access_fail：接入失败。
    
    **默认取值：**
    无
  --task_id
    optional    string    query    **参数解释：**
    模型优化任务ID，标识任务的唯一标识符。获取方法请参考查询模型优化任务列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    真实存在的模型优化任务ID字符串。
    
    **默认取值：**
    无
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsModelDeployments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsModelDeployments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "model_name": "value",
    "model_service_name": "value",
    "offset": 1,
    "status": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsModelDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足条件的部署记录总数，用于计算分页总页数，单位：个（记录总数）。
    
    **取值范围：**
    大于等于0的整数。
  status_count.deploying
    integer    **参数解释：**
    部署中任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.running
    integer    **参数解释：**
    运行中任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopping
    integer    **参数解释：**
    停止中任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopped
    integer    **参数解释：**
    已停止任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.starting
    integer    **参数解释：**
    启动中任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.fail
    integer    **参数解释：**
    部署失败任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.deleting
    integer    **参数解释：**
    删除中任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  status_count.access_fail
    integer    **参数解释：**
    接入失败任务个数，单位：个。
    
    **取值范围：**
    0-1000的整数。
  deployments.[N].id
    string    **参数解释：**
    部署任务ID，标识部署任务的唯一标识符。
    
    **取值范围：**
    UUID格式字符串。
  deployments.[N].task_id
    string    **参数解释：**
    关联的模型优化任务ID。
    
    **取值范围：**
    任务ID字符串。
  deployments.[N].product_id
    string    **参数解释：**
    模型优化任务产物ID。
    
    **取值范围：**
    产物ID字符串。
  deployments.[N].task_name
    string    **参数解释：**
    模型优化任务名称。
    
    **取值范围：**
    任务名称字符串。
  deployments.[N].agent.type
    string    **参数解释：**
    智能体类型，区分优化目标是单智能体还是工作流。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    单智能体agent，工作流workflow。
    
    **默认取值：**
    无
  deployments.[N].agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  deployments.[N].agent.version
    string    **参数解释：**
    智能体版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    版本号字符串。
    
    **默认取值：**
    latest
  deployments.[N].agent.node_type
    string    **参数解释：**
    工作流节点类型，仅当type为workflow时有效，指定优化工作流中的哪类节点。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    意图识别intent_detection，大模型llm。
    
    **默认取值：**
    无
  deployments.[N].agent.node_id
    string    **参数解释：**
    工作流节点ID，对应工作流中特定节点的唯一标识。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的工作流需要是“已提交”状态。
    
    **约束限制：**
    仅当type为workflow时生效。
    
    **取值范围：**
    有效节点标识符字符串。
    
    **默认取值：**
    无
  deployments.[N].model_name
    string    **参数解释：**
    被调优的模型名称。
    
    **取值范围：**
    模型名称字符串。
  deployments.[N].ma_service_id
    string    **参数解释：**
    ModelArts服务ID，关联底层ModelArts平台的服务实例。
    
    **取值范围：**
    ModelArts侧的服务ID字符串。
  deployments.[N].model_provider_id
    string    **参数解释：**
    模型提供商ID，标识模型来源的服务商。
    
    **取值范围：**
    提供商标识字符串。
  deployments.[N].model_service_id
    string    **参数解释：**
    模型服务ID，本平台生成的服务唯一标识。
    
    **取值范围：**
    模型服务唯一标识字符串。
  deployments.[N].model_service_name
    string    **参数解释：**
    模型服务名称。
    
    **取值范围：**
    模型服务显示名称
  deployments.[N].api_url
    string    **参数解释：**
    部署服务API地址。
    
    **取值范围：**
    合法的URL字符串。
  deployments.[N].status
    string    **参数解释：**
    部署服务状态。
    
    **取值范围：**
    deploying：部署中，running：运行中，stopping：停止中，stopped：已停止，starting：启动中，fail：部署失败，deleting：删除中，access_fail：接入失败。
  deployments.[N].created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  deployments.[N].fail_reason
    string    **参数解释：**
    部署错误信息。
    
    **取值范围：**
    无。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deployments": [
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
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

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
