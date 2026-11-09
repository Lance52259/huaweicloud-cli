# CreateUploadByUrl

## 典型场景 ##
  UGC场景URL拉取上传，当前仅为斗鱼提供<br/>


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/customization/upload-by-url`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud VOD CreateUploadByUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateUploadByUrl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket": "string",
    "callback_url": "string",
    "file_type": "string",
    "object": "string",
    "session_context": "string",
    "title": "string",
    "url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD CreateUploadByUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
