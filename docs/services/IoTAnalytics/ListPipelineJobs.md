# ListPipelineJobs

获取用户下的所有管道作业，支持分页。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/pipelines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_source_id
    optional    string    query    数据源Id
  --data_store_group_id
    optional    string    query    存储组Id
  --data_store_id
    optional    string    query    数据存储Id
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --operator_class_name
    optional    string    query    包含的管道类名
  --pipeline_name
    optional    string    query    管道名称
  --sync_status
    optional    boolean    query    立即同步作业状态，默认是false
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListPipelineJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListPipelineJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "data_source_id": "value",
    "data_store_group_id": "value",
    "data_store_id": "value",
    "limit": 1,
    "offset": 1,
    "operator_class_name": "value",
    "pipeline_name": "value",
    "sync_status": true
  }
}
```

```bash
hcloud IoTAnalytics ListPipelineJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  pipelines.[N].pipeline_id
    string    管道ID
  pipelines.[N].pipeline_name
    string    管道名称
  pipelines.[N].data_source_id
    string    数据源ID
  pipelines.[N].data_store_list.[N].data_store_id
    string    存储ID
  pipelines.[N].data_store_list.[N].data_store_group_id
    string    存储组ID
  pipelines.[N].data_store_list.[N].product_id
    string    产品ID
  pipelines.[N].pipeline_description
    string    管道描述
  pipelines.[N].tag_list.[N].operator_id
    string    算子Id
  pipelines.[N].tag_list.[N].data_store_id
    string    存储ID
  pipelines.[N].tag_list.[N].tag
    string    标签信息
  pipelines.[N].pipeline_state
    string    管道状态
  pipelines.[N].status
    string    操作状态
  pipelines.[N].rtu
    integer    运行管道的RTU个数
  pipelines.[N].created_time
    string    创建时间
  pipelines.[N].modified_time
    string    修改时间
  pipelines.[N].user_id
    string    用户ID
  pipelines.[N].has_savepoint
    boolean    已停止的管道作业是否有历史缓存数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "pipelines": [
    {
      "created_time": "string",
      "data_source_id": "string",
      "data_store_list": [
        {
          "data_store_group_id": "string",
          "data_store_id": "string",
          "product_id": "string"
        }
      ],
      "has_savepoint": true,
      "modified_time": "string",
      "pipeline_description": "string",
      "pipeline_id": "string",
      "pipeline_name": "string",
      "pipeline_state": "string",
      "rtu": 0,
      "status": "string",
      "tag_list": [
        {
          "data_store_id": "string",
          "operator_id": "string",
          "tag": "string"
        }
      ],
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
