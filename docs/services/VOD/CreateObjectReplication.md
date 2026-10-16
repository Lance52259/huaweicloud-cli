# CreateObjectReplication

## 典型场景 ##
  触发从用户obs桶复制内容到用户obs桶，当前仅为斗鱼提供<br/>


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/customization/object-replication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud VOD CreateObjectReplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateObjectReplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "callback_url": "value",
    "category_id": "value",
    "dest_info": {
      "bucket": "value",
      "object": "value",
      "region": "value"
    },
    "file_type": "value",
    "session_context": "value",
    "src_info": {
      "bucket": "value",
      "object": "value",
      "region": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateObjectReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
