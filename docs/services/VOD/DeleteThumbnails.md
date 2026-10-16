# DeleteThumbnails

删除媒资对应的截图，支持批量删除单个媒资下的多个截图结果，一次最多能删除十个。


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/asset/thumbnails`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    optional    string    query    媒资ID
  --task_id
    optional    array<string>    query    删除指定截图任务的截图结果，一次最多10个
```

## 请求示例

1. 执行 `hcloud VOD DeleteThumbnails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD DeleteThumbnails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "task_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VOD DeleteThumbnails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_result_array.[N].asset_id
    string    删除截图结果对应的媒资id
  delete_result_array.[N].task_id
    string    删除截图结果对应的任务id
  delete_result_array.[N].status
    string    删除状态。
    
    取值如下：
    - DELETED：已删除。
    - FAILED：删除失败。
    - UNKNOW：未知原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
