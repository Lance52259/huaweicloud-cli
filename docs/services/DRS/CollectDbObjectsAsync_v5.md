# CollectDbObjectsAsync

提交查询数据库对象信息。例如：
- 当type取值为source时，表示查询源库库表信息。
- 当源库库表信息有变化时，则type取值为source，is_refresh取值为true。
- 当已同步到目标库的库表信息过大，需要提前将数据加载到缓存中时，type取值为synchronized。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/db-objects/collect`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --type
    required    string    query    查询对象信息类型。
    取值：
    - source：查询源库对象信息。
    - modified：查询已选择的（已同步的和未下发的）对象信息。
    - synchronized：查询已同步的（已下发的）对象信息 ， 使用场景在任务处于全量中或者增量中。
  --db_names
    optional    array<string>    query    查询指定库的信息。
  --is_refresh
    optional    boolean    query    是否强制刷新。
    取值：
    - true：是，表示从源库重新查询。   
    - false：否，表示从已缓存中数据查询。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud DRS CollectDbObjectsAsync/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CollectDbObjectsAsync/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_names": [
      "value1"
    ],
    "is_refresh": true,
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud DRS CollectDbObjectsAsync/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    查询结果id
  status
    string    查询状态
    pending：处理中
    failed：失败
    success：成功
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "job_id": "2fccbe0d-4e6b-4957-981a-edca4e2jb201",
  "status": "pending"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
