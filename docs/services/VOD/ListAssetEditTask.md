# ListAssetEditTask

查询编辑任务

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/editing/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --limit
    optional    integer    query    查询一页返回数，默认10，最大支持100
  --offset
    optional    integer    query    查询偏移量，默认0
  --task_id
    optional    string    query    编辑任务ID
```

## 请求示例

1. 执行 `hcloud VOD ListAssetEditTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListAssetEditTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "task_id": "value"
  }
}
```

```bash
hcloud VOD ListAssetEditTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    任务总数
  tasks.[N].task_id
    string    编辑任务ID
  tasks.[N].asset_id
    string    输出的媒资ID
  tasks.[N].status
    string    任务状态
    - WAITING 等待中
    - PROCESSING 处理中；
    - SUCCEED 成功；
    - FAILED 失败；
    - CANCEL 已取消；
  tasks.[N].progress
    integer    进度，取值0-100
  tasks.[N].create_time
    string    任务创建时间，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z
  tasks.[N].end_time
    string    任务结束时间，格式按照RFC3339，UTC时间，如2020-09-01T18:50:20Z，当任务结束时才有值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "asset_id": "string",
      "create_time": "string",
      "end_time": "string",
      "progress": 0,
      "status": "string",
      "task_id": "string"
    }
  ],
  "total": 0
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
