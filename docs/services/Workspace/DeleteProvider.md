# DeleteProvider

删除供应商。删除成功后自动删除下属所有模型记录；触发模型重新下发事件。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`DELETE /v3/ai-agents/model-providers/{{provider_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --provider_id
    required    string    path    供应商id。
```

## 请求示例

```bash
hcloud Workspace DeleteProvider --cli-profile=profileName --provider_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
