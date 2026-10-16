# ShowTaskOverviewInWorkspace

该接口用于展示工作共享空间内任务的概览信息。包含：

- 任务总数（total_count）：在该空间内已创建的实景三维任务数量。
- 运行中数量（running_count）：在该空间内正在运行的实景三维任务数量，包含的任务状态有PENDING、STARTING、RUNNING、STOPPING。
- 成功数量（success_count）：在该空间内执行成功的任务数量，包含的任务状态有SUCCESS、STOP_SUCCESS。
- 失败数量（failed_count）：在该空间内执行失败的任务数量，包含的任务状态有START_FAILED、FAILED。
- 已归档数量（archived_count）：在该空间内已归档的任务数量，包含的任务状态有ARCHIVED。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/{{workspace_id}}/tasks/overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    工作共享空间ID。
```

## 请求示例

```bash
hcloud KooMap ShowTaskOverviewInWorkspace --cli-profile=profileName --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    统计的工作共享空间ID。
  total_count
    integer    任务总数。
  running_count
    integer    运行中数量。
  success_count
    integer    成功数量。
  failed_count
    integer    失败数量。
  archived_count
    integer    已归档数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "archived_count": 0,
  "failed_count": 0,
  "running_count": 0,
  "success_count": 1,
  "total_count": 1,
  "workspace_id": "c734a30b6c5f42cfaf49e01eb6903xxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
