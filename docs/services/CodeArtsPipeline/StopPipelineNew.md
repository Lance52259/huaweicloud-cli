# StopPipelineNew

停止流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v3/pipelines/{{pipeline_id}}/stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pipeline_id
    required    string    path    流水线ID
  --build_id
    required    string    query    流水线执行ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline StopPipelineNew --cli-profile=profileName --pipeline_id=value --build_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipeline_id
    string    流水线ID
  pipeline_name
    string    流水线名字
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_id": "8ea695be977c4556bde87f28bdcc33b3",
  "pipeline_name": "接口测试流水线_80611"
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
