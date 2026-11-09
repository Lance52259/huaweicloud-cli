# BatchSyncMetadata

元数据实时同步接口，支持批量。该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/metadata/async-bulk`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio BatchSyncMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchSyncMetadata --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "engine": "DLI",
    "engine_version": "string",
    "events": [
      {
        "event_message": {},
        "event_ts": 0,
        "event_type": "AddForeignKeyEvent"
      }
    ],
    "instance_id": "string",
    "project_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio BatchSyncMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
