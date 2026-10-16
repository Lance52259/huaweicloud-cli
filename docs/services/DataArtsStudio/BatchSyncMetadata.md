# BatchSyncMetadata

元数据实时同步接口，支持批量。该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/metadata/async-bulk`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    optional    string    body    引擎服务名称,DLI DWS MRS
  --engine_version
    optional    string    body    引擎版本信息
  --events.[N].event_message
    optional    object    body    事件消息，Map<String,Object>结构
  --events.[N].event_ts
    optional    integer    body    事件发生时的时间戳
  --events.[N].event_type
    optional    string    body    事件类型
  --instance_id
    optional    string    body    引擎的实例ID, MRS DWS必填
  --project_id
    optional    string    body    项目ID，DLI必填
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchSyncMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchSyncMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine": "value",
    "engine_version": "value",
    "events": [
      {
        "event_message": "value",
        "event_ts": 1,
        "event_type": "value"
      }
    ],
    "instance_id": "value",
    "project_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchSyncMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
