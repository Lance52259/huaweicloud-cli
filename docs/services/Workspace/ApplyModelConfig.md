# ApplyModelConfig

批量关联模型分组与资源。支持根据模型分组关联桌面/桌面标签，也支持根据桌面/桌面标签关联模型分组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-configs/apply`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --items.[N].group_id
    required    string    body    模型分组ID。
  --items.[N].resource_id
    required    string    body    资源ID（Agent实例ID或桌面标签key:value）。
  --items.[N].resource_type
    required    string    body    资源类型（DESKTOP-桌面实例，DESKTOP_TAG-桌面标签）。
```

## 请求示例

```bash
hcloud Workspace ApplyModelConfig --cli-profile=profileName --items.[N].group_id=value --items.[N].resource_id=value --items.[N].resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    请求总数。
  success_count
    integer    成功数量。
  failed_count
    integer    失败数量。
  failed_details.[N].group_id
    string    模型分组ID。
  failed_details.[N].resource_id
    string    资源ID。
  failed_details.[N].reason
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_count": 1,
  "failed_details": [
    {
      "group_id": "group-uuid-002",
      "reason": "Agent实例不存在",
      "resource_id": "agent-instance-002"
    }
  ],
  "success_count": 2,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
