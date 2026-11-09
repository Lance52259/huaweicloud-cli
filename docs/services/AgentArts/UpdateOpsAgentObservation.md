# UpdateOpsAgentObservation

更新智能体信息

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/observation/agents/{{agent_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agent_id
    required    string    path    智能体或工作流id
  --resource_name
    required    string    body    资源名称
  --aom_access_code
    optional    string    body    aom access_code，加密存储，非必填
  --aom_prom_id
    optional    string    body    aom的app_id，非必填
  --apm_app_id
    optional    string    body    apm的app_id，非必填
  --apm_app_token
    optional    string    body    apm token，加密存储，非必填
  --create_by
    optional    string    body    创建人
  --create_time
    optional    integer    body    创建时间
  --lts_group_id
    optional    string    body    lts_group_id，非必填
  --lts_label_name
    optional    string    body    用于过滤lts日志标签的，key是 __labels__.task_name，对于需要查询日志上报的应用，必填，studio发布的应用必填，否则无法查询到应用日志
  --lts_stream_id
    optional    string    body    lts_stream_id，非必填
  --resource_id
    optional    string    body    资源id
  --resource_type
    optional    string    body    智能体类型,agent单智能体,multiagent,workflow工作流
  --source
    optional    string    body    studio, agentrun, api 三种类型，默认为studio
  --status
    optional    string    body    状态,published发布,draft草稿
  --update_by
    optional    string    body    更新人
  --updated_time
    optional    integer    body    更新时间
  --version
    optional    string    body    版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts UpdateOpsAgentObservation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsAgentObservation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "aom_access_code": "encrypted_access_code",
    "aom_prom_id": "aom123456",
    "apm_app_id": "apm123456",
    "apm_app_token": "encrypted_token",
    "create_by": "string",
    "create_time": 0,
    "lts_group_id": "lts_group_123",
    "lts_label_name": "jiuwen-123456",
    "lts_stream_id": "lts_stream_123",
    "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "resource_name": "天气智能体",
    "resource_type": "agent",
    "source": "studio",
    "status": "published",
    "update_by": "string",
    "updated_time": 0,
    "version": "string"
  },
  "path": {
    "agent_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts UpdateOpsAgentObservation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  resource_id
    string    资源id
  resource_name
    string    资源名称
  resource_type
    string    资源类型 agent单智能体 workflow工作流 multiagents多智能体
  status
    string    状态 published发布态 draft草稿态
  created_at
    string    **参数解释：**
    该合成条目生成的精确时间戳。
    **约束限制：**
    符合ISO8601标准。
    **取值范围：**
    日期时间字符串。
    **默认取值：**
    不涉及。
  updated_at
    string    **参数解释：**
    该合成条目生成的精确时间戳。
    **约束限制：**
    符合ISO8601标准。
    **取值范围：**
    日期时间字符串。
    **默认取值：**
    不涉及。
  version
    string    版本
  source
    string    studio, agentrun, api 三种类型，默认为studio
  apm_app_id
    string    apm的app_id，非必填
  aom_prom_id
    string    aom的app_id，非必填
  apm_app_token
    string    apm token，加密存储，非必填
  aom_access_code
    string    aom access_code，加密存储，非必填
  lts_group_id
    string    lts_group_id，非必填
  lts_stream_id
    string    lts_stream_id，非必填
  lts_label_name
    string    用于过滤lts日志标签的，key是 __labels__.task_name，对于需要查询日志上报的应用，必填，studio发布的应用必填，否则无法查询到应用日志
  apm_exporter_endpoint
    string    apm上报地址
  aom_exporter_endpoint
    string    aom上报地址
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "aom_access_code": "encrypted_access_code",
  "aom_exporter_endpoint": "string",
  "aom_prom_id": "aom123456",
  "apm_app_id": "apm123456",
  "apm_app_token": "encrypted_token",
  "apm_exporter_endpoint": "string",
  "created_at": "2026-03-12T02:09:01.199Z",
  "lts_group_id": "lts_group_123",
  "lts_label_name": "jiuwen-123456",
  "lts_stream_id": "lts_stream_123",
  "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
  "resource_name": "天气智能体",
  "resource_type": "agent",
  "source": "studio",
  "status": "published",
  "updated_at": "2026-03-12T02:09:01.199Z",
  "version": "string"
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
