# DeletePipelineTemplate

删除流水线模板

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`DELETE /v5/{{tenant_id}}/api/pipeline-templates/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --template_id
    required    string    path    模板ID
  --tenant_id
    required    string    path    租户ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline DeletePipelineTemplate --cli-profile=profileName --template_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templateId": "8178e40e7525419596a2c02e0c12e690"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
