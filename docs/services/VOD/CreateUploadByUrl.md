# CreateUploadByUrl

## 典型场景 ##
  UGC场景URL拉取上传，当前仅为斗鱼提供<br/>


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/customization/upload-by-url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bucket
    optional    string    body    OBS的bucket名称。
  --callback_url
    optional    string    body    回调url
  --file_type
    optional    string    body    视频类型<br/>
  --object
    optional    string    body    文件的存储路径。
  --session_context
    optional    string    body    自定义上下文，回调时会回调给用户，透传信息
  --title
    optional    string    body    媒资标题</br>
  --url
    optional    string    body    视频源文件URL</br>
```

## 请求示例

1. 执行 `hcloud VOD CreateUploadByUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateUploadByUrl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket": "value",
    "callback_url": "value",
    "file_type": "value",
    "object": "value",
    "session_context": "value",
    "title": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateUploadByUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    拉取任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
