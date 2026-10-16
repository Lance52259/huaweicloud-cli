# ListInstanceStatistics

查询 Agent 实例统计信息，包括桌面总数、未配置模型桌面数、未配置通道桌面数、存在风险桌面数。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/instances/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ai_agent_type
    optional    string    query    Agent 类型
```

## 请求示例

```bash
hcloud Workspace ListInstanceStatistics --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    桌面总数
  unconfigured_model_count
    integer    未配置模型桌面数
  unconfigured_channel_count
    integer    未配置通道桌面数
  risk_count
    integer    存在风险桌面数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "risk_count": 5,
  "total_count": 100,
  "unconfigured_channel_count": 15,
  "unconfigured_model_count": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
