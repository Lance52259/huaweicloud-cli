# CreateOpsModelTuningTaskExampleData

使用示例数据创建示例工作流和示例数据集。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/model-tuning-task-example-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts CreateOpsModelTuningTaskExampleData --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  dataset.id
    string    **参数解释：**
    数据集ID，标识已创建的训练数据集。可通过获取评测集列表接口查询，注意需要使用latest_version不为空的数据集，不为空即表示该数据集已经执行过发布。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数据集ID，可通过[查询数据集列表](https://support.huaweicloud.com/api-agentarts/ListOpsDatasets.html)接口获取。
    
    **默认取值：**
    无
  dataset.version
    string    **参数解释：**
    数据集版本。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数据集版本号字符串。
    
    **默认取值：**
    无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent": {
    "id": "workxxxx",
    "node_id": "intent",
    "node_type": "intent_detection",
    "type": "workflow"
  },
  "dataset": {
    "id": "datasetxxxx",
    "version": "1.0.0"
  }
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
