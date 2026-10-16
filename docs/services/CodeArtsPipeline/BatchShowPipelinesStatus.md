# BatchShowPipelinesStatus

批量获取流水线状态和阶段信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/pipelines/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pipeline_ids
    required    string    query    要获取状态的流水线ID，用逗号隔开
```

## 请求示例

```bash
hcloud CodeArtsPipeline BatchShowPipelinesStatus --cli-profile=profileName --pipeline_ids=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "build_id": "25",
    "detail_url": "https://xxxxx",
    "end_time": "2022-09-09 00:00:24",
    "executor": "devcloud_devcloud_h00485561_01",
    "modify_url": "https://xxxxxx",
    "pipeline_id": "92a65e2337174fabbdbccda97ab7ffad",
    "pipeline_name": "PipelineSvc测试勿删_继续执行",
    "result": "error",
    "stages": [
      {
        "display_name": "源代码",
        "dsl_method": "initial",
        "name": "initial",
        "order": 1,
        "parameters": null,
        "result": "success",
        "status": "completed"
      },
      {
        "display_name": "构建",
        "dsl_method": "build",
        "name": "state_3",
        "order": 2,
        "parameters": null,
        "result": "success",
        "status": "completed"
      }
    ],
    "start_time": "2022-09-09 00:00:00",
    "status": "completed"
  }
]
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
