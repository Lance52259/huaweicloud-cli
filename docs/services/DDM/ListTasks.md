# ListTasks

查询任务列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    number    query    开始时间。
  --start_time
    required    number    query    开始时间。
  --limit
    optional    integer    query    query
  --offset
    optional    integer    query    offset
```

## 请求示例

1. 执行 `hcloud DDM ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DDM ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    分页偏移量。
  limit
    integer    一页数量。
  total
    integer    总条数。
  jobs.[N].id
    string    任务id。
  jobs.[N].name
    string    任务名称。
  jobs.[N].status
    string    任务状态。
  jobs.[N].created_time
    string    开始时间。
  jobs.[N].end_time
    string    结束时间。
  jobs.[N].process
    string    过程。
  jobs.[N].instance_name
    string    实例名称。
  jobs.[N].instance_id
    string    实例id。
  jobs.[N].operations.[N]
    array<string>    操作。
  jobs.[N].database_name
    string    逻辑库名称。
  jobs.[N].fail_reason
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
