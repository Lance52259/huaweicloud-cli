# ListOpsAgentObservation

查询应用列表接口

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/observation/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page
    required    integer    query    查询页面，最小为1
  --page_size
    required    integer    query    查询结果每页最多显示的条数
  --agent_id
    optional    string    query    智能体id
  --agent_name
    optional    string    query    智能体名称
  --agent_type
    optional    string    query    智能体类型,agent单智能体,multiagents多智能体,workflow工作流,all全部
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAgentObservation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAgentObservation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agent_id": "value",
    "agent_name": "value",
    "agent_type": "value",
    "page": 1,
    "page_size": 1
  }
}
```

```bash
hcloud AgentArts ListOpsAgentObservation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_info_list.[N].source
    string    **参数解释**：
    智能体来源。
    
    **取值范围**：
      - studio
      - agentrun
      - api
  app_info_list.[N].agent_id
    string    **参数解释**：
    智能体ID。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].name
    string    **参数解释**：
    智能体名称。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].agent_type
    string    **参数解释**：
    智能体类型。
    
     **取值范围**：
     - agent：单智能体。
     - multiagents：多智能体。
     - workflow：工作流。
  app_info_list.[N].create_time
    integer    **参数解释**：
    创建时间。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].total_token
    number    **参数解释**：
    按照给定时间计算出tokens消耗。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].avg_request_count
    number    **参数解释**：
    平均请求次数 单位为分钟。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].avg_duration_time
    number    **参数解释**：
    平均延迟时间 延迟时间总和除以次数。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].avg_fail_count
    number    **参数解释**：
    平均请求失败次数 单位为分钟。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].apm_app_id
    string    **参数解释**：
    apm的app_id，非必填。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].aom_prom_id
    string    **参数解释**：
    aom的app_id，非必填。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].apm_app_token
    string    **参数解释**：
    apm token，加密存储，非必填。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].aom_access_code
    string    **参数解释**：
    aom access_code，加密存储，非必填。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].lts_group_id
    string    **参数解释**：
    lts_group_id，非必填。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].lts_stream_id
    string    **参数解释**：
    lts_stream_id，非必填。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].lts_label_name
    string    **参数解释**：
    用于过滤lts日志标签。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].apm_exporter_endpoint
    string    **参数解释**：
    apm上报地址。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].aom_exporter_endpoint
    string    **参数解释**：
    aom上报地址。
    
    **取值范围**：
    不涉及。
  app_info_list.[N].deleted
    integer    **参数解释**：
    是否被刪除。
    
    **取值范围**：
    不涉及。
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_info_list": [
    {
      "agent_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
      "agent_type": "agent",
      "aom_access_code": "encrypted_access_code",
      "aom_exporter_endpoint": "string",
      "aom_prom_id": "aom123456",
      "apm_app_id": "apm123456",
      "apm_app_token": "encrypted_token",
      "apm_exporter_endpoint": "string",
      "avg_duration_time": 0,
      "avg_fail_count": 0,
      "avg_request_count": 0,
      "create_time": 1773104973000,
      "deleted": 0,
      "lts_group_id": "lts_group_123",
      "lts_label_name": "jiuwen-123456",
      "lts_stream_id": "lts_stream_123",
      "name": "天气查询助手",
      "source": "string",
      "total_token": 0
    }
  ],
  "total_count": 20
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.05000001",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
