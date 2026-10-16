# ShowTaskOverview

查看工作共享空间下的任务概览，包括全部任务数量以及成功、执行中、失败、已归档状态的任务数量。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/kmp-control/tasks/overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    query    任务所属工作共享空间ID。
```

## 请求示例

```bash
hcloud KooMap ShowTaskOverview --cli-profile=profileName --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    空间下任务总数。
  finished
    integer    空间下已处理完成任务，已归档任务总数量。
  unfinished
    integer    空间下执行中任务数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "finished": 8,
  "total": 10,
  "unfinished": 2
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
