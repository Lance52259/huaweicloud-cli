# DeleteImChannel

删除指定 Agent 实例上某个平台的 IM 通道配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`DELETE /v3/ai-agents/{{id}}/im-channels/{{platform}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    Agent 实例主键 ID
  --platform
    required    string    path    IM 平台类型：wecom / feishu / dingtalk-connector
```

## 请求示例

```bash
hcloud Workspace DeleteImChannel --cli-profile=profileName --id=value --platform=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
