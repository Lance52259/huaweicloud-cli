# ShowJobs

获取用户下的所有实时分析作业，支持分页。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/streaming/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_input_type
    optional    string    query    接收数据类型，支持两种接收数据类型：“管道数据”、“资产数据”。管道数据：“实时分析”使用来自“数据管道”的数据进行分析，并可将数据输出到其他云服务。资产数据：“实时分析”使用来自“资产模型”的数据进行分析，并将分析后的结果返回给“资产模型”，丰富资产模型。
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --sync_status
    optional    boolean    query    立即同步作业状态，默认是false
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ShowJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ShowJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_input_type": "value",
    "limit": 1,
    "offset": 1,
    "sync_status": true
  }
}
```

```bash
hcloud IoTAnalytics ShowJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  jobs.[N].job_id
    string    作业ID
  jobs.[N].job_name
    string    作业名称
  jobs.[N].job_input_type
    string    接收数据类型
  jobs.[N].job_description
    string    作业描述
  jobs.[N].job_state
    string    作业状态
  jobs.[N].status
    string    操作状态
  jobs.[N].rtu
    integer    运行作业的RTU个数
  jobs.[N].created_time
    string    创建时间
  jobs.[N].modified_time
    string    修改时间
  jobs.[N].user_id
    string    用户ID
  jobs.[N].has_savepoint
    boolean    已停止作业是否有历史缓存数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "jobs": [
    {
      "created_time": "string",
      "has_savepoint": true,
      "job_description": "string",
      "job_id": "string",
      "job_input_type": "string",
      "job_name": "string",
      "job_state": "string",
      "modified_time": "string",
      "rtu": 0,
      "status": "string",
      "user_id": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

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

该云服务完整的错误码表见 [errors.md](errors.md)。
