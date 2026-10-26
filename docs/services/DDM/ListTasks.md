# ListTasks

查询任务列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
