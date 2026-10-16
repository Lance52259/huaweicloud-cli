# ListExecutions

查询作业工单列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/executions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --creator
    optional    string    query    创建人，模糊查询
  --document_id
    optional    string    query    作业id
  --document_name
    optional    string    query    作业名称，模糊查询
  --end_time
    optional    integer    query    结束时间，小于
  --exclude_child_executions
    optional    boolean    query    列表查询不返回子工单
  --limit
    optional    integer    query    分页参数：每页返回记录个数限制 不传默认第一页查10个
  --offset
    optional    integer    query    分页参数：从offset指定的下一条数据开始查询，不传默认0
  --start_time
    optional    integer    query    开始时间，大于
  --tags
    optional    string    query    标签过滤条件，例：?tags=key1=value1,key2=value2
```

## 请求示例

1. 执行 `hcloud COC ListExecutions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListExecutions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "creator": "value",
    "document_id": "value",
    "document_name": "value",
    "end_time": 1,
    "exclude_child_executions": true,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "tags": "value"
  }
}
```

```bash
hcloud COC ListExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.[N].id
    string    id
  data.[N].execution_id
    string    工单唯一id
  data.[N].document_name
    string    作业名称
  data.[N].document_id
    string    作业id
  data.[N].document_version_id
    string    作业版本id
  data.[N].document_version
    string    作业版本号
  data.[N].start_time
    integer    工单执行开始时间
  data.[N].end_time
    integer    工单执行结束时间
  data.[N].update_time
    integer    工单更新时间
  data.[N].creator
    string    工单创建时间
  data.[N].status
    string    工单状态
  data.[N].description
    string    工单执行描述
  data.[N].parameters.[N].key
    string    参数名
  data.[N].parameters.[N].value
    string    参数值
  data.[N].sys_tags.[N].key
    string    标签的key
  data.[N].sys_tags.[N].value
    string    标签的value
  data.[N].tags.[N].key
    string    标签的key
  data.[N].tags.[N].value
    string    标签的value
  data.[N].type
    string    工单类型：BATCH、RATE_CONTROL、NORMAL
  data.[N].target_parameter_name
    string    速率模式执行指定参数
  data.[N].targets.[N].key
    string    速率模式执行类型,InstanceValues
  data.[N].targets.[N].values.[N]
    array<object>    速率模式执行元素，目前只支持cmdb资源
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "string"
  ],
  "error_code": "string",
  "error_msg": "string",
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
