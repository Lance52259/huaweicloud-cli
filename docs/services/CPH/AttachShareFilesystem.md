# AttachShareFilesystem

将指定的共享文件系统挂载到多个云手机服务器。单个共享文件系统同时挂载的服务器数量建议不超过50台。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/servers/attach-share-filesystem`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    body    共享文件系统id。
  --server_ids.[N]
    required    array<string>    body    云手机服务器id列表。一次最多挂载20台。
  --type
    required    string    body    共享文件系统类型，当前仅支持“sfs_turbo”。
  --path
    optional    string    body    合法的的子目录全路径，不填时默认挂载文件系统的根目录。
```

## 请求示例

1. 执行 `hcloud CPH AttachShareFilesystem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH AttachShareFilesystem --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": "value",
    "path": "value",
    "server_ids": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH AttachShareFilesystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].server_id
    string    云手机服务器的唯一标识ID，云手机服务器相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    "string"
  ],
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "jobs": [
    "string"
  ],
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
