# ShowWorkflowExecutionForPage

分页获取指定函数流执行实例列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    函数工作流ID
  --limit
    required    integer    query    分页查询，每页查询数据条数，取值范围：1,2,3...100
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --end_time
    optional    string    query    查询结束时间，UTC时间，格式：YYYY-MM-DD hh:mm:ss。若终止时间未填写，以起始时间后退3天未终止时间。若均未填写，默认查询最近3天数据。
  --start_time
    optional    string    query    查询开始时间，UTC时间，格式：YYYY-MM-DD hh:mm:ss。若起始时间未填写，以终止时间前推3天为起始时间。
```

## 请求示例

1. 执行 `hcloud FunctionGraph ShowWorkflowExecutionForPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ShowWorkflowExecutionForPage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud FunctionGraph ShowWorkflowExecutionForPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    返回所有满足条件的对象个数
  size
    integer    返回对象的大小
  executions.[N].workflow_id
    string    函数流ID
  executions.[N].execution_id
    string    函数流执行ID
  executions.[N].status
    string    函数流执行状态
  executions.[N].begin_time
    string    开始时间（格式为yyyy-MM-dd'T'HH:mm:ss'Z',UTC时间）。
  executions.[N].end_time
    string    结束时间（格式为yyyy-MM-dd'T'HH:mm:ss'Z',UTC时间）。
  executions.[N].last_update_time
    string    结束时间（格式为yyyy-MM-dd'T'HH:mm:ss'Z',UTC时间）。
  executions.[N].created_by
    string    -
  executions.[N].workflow_urn
    string    函数流执行urn
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
