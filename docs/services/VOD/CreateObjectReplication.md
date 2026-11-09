# CreateObjectReplication

## 典型场景 ##
  触发从用户obs桶复制内容到用户obs桶，当前仅为斗鱼提供<br/>


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/customization/object-replication`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --dest_info.bucket
    required    string    body    OBS的bucket名称
  --dest_info.object
    required    string    body    OBS对象路径
  --src_info.bucket
    required    string    body    OBS的bucket名称
  --src_info.object
    required    string    body    OBS对象路径
  --callback_url
    optional    string    body    回调地址，为空则不回调
  --category_id
    optional    object    body    媒资分类id
  --dest_info.region
    optional    string    body    桶所在区域
  --file_type
    optional    string    body    源文件类型
  --session_context
    optional    string    body    自定义上下文，回调时会回调给用户，透传信息
  --src_info.region
    optional    string    body    桶所在区域
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD CreateObjectReplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateObjectReplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "callback_url": "string",
    "category_id": {},
    "dest_info": {
      "bucket": "string",
      "object": "string",
      "region": "string"
    },
    "file_type": "string",
    "session_context": "string",
    "src_info": {
      "bucket": "string",
      "object": "string",
      "region": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD CreateObjectReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "objectReplication-5bxxxxxxx47699b00917c0d8cfba4"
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
