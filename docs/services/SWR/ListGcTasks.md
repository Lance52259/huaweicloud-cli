# ListGcTasks

查询制品清理的任务列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/system/gc`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    条目数量，用于分页查询，默认值为10，最大值为100
  --marker
    optional    string    query    分页查询时的查询标记，使用上一次接口调用返回的next_marker值，默认值从第一条数据查询。**注意：marker和limit参数需要配套使用。**
  --status
    optional    string    query    任务状态，Success：已完成，Stopped：已停止，Running：清理中，Pending：排队中，Error：失败。
```

## 请求示例

1. 执行 `hcloud SWR ListGcTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListGcTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "status": "value"
  }
}
```

```bash
hcloud SWR ListGcTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    下一次分页查询的起始标记。如果未返回该值，则表示数据已查询完毕
  tasks.[N].id
    integer    gc任务的ID。
  tasks.[N].job_name
    string    gc任务的名称。
  tasks.[N].job_kind
    string    任务类型，MANUAL：手动执行，SCHEDULE：定时执行。
  tasks.[N].job_parameters.delete_untagged
    boolean    是否删除无tag的制品；默认为false，不删除无tag的制品。
  tasks.[N].job_parameters.workers
    integer    并行执行制品清理任务的工作者数量，最小值为1，最大值为5。
  tasks.[N].job_parameters.dry_run
    boolean    是否模拟执行任务；默认值为false，非模拟运行。
  tasks.[N].job_parameters.purged_blobs
    integer    清理镜像层的个数。
  tasks.[N].job_parameters.purged_manifests
    integer    清理镜像manifest的个数。
  tasks.[N].job_parameters.freed_space
    integer    释放的镜像存储空间大小(单位为字节)。
  tasks.[N].job_status
    string    gc任务的状态，Success：已完成，Stopped：已停止，Running：清理中，Pending：排队中，Error：失败。
  tasks.[N].creation_time
    string    gc任务的创建时间。
  tasks.[N].update_time
    string    gc任务的更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"page_info\": {\n    \"next_marker\": \"eyJpZCI6MTIzNH0=\"\n  },\n  \"tasks\": [\n    {\n      \"id\": 1001,\n      \"job_name\": \"daily-gc-task\",\n      \"job_kind\": \"SCHEDULE\",\n      \"job_parameters\": {\"delete_untagged\":true,\"dry_run\":true,\"workers\":3}\",\n      \"job_status\": \"Success\",\n      \"creation_time\": \"2024-01-20T10:00:00Z\",\n      \"update_time\": \"2024-01-26T02:30:15Z\"\n    }\n  ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
