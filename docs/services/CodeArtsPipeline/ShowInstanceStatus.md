# ShowInstanceStatus

检查流水线创建状态

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/templates/{{task_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowInstanceStatus --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_id": "4f73c81f5d98455eab7a2fda2f3d2434",
  "pipeline_name": "pipeline-20200316144601",
  "pipeline_url": "https://xxx/3560a08e3c5143c5bb0236e0ef910926/pipeline/detail/4f73c81f5d98455eab7a2fda2f3d2434",
  "task_id": "eafaff0bf9094d3d8456d13dddf67b40",
  "task_status": "succeeded"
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
