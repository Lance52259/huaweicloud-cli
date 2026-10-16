# ShowHistoryTasks

查询刷新预热任务。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/historytasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_date
    optional    integer    query    查询结束时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --file_type
    optional    string    query    默认是文件file。file：文件,directory：目录。
  --order_field
    optional    string    query    用来排序的字段，支持的字段有“task_type”：任务的类型，“total”：url总数，“processing”：处理中的url个数， “succeed”：成功处理的url个数，“failed”：处理失败的url个数，“create_time”：任务的创建时间。order_field和order_type必须同时传值，否则使用默认值"create_time" 和 "desc"：降序。
  --order_type
    optional    string    query    desc：降序，或者asc：升序。默认值desc。
  --page_number
    optional    integer    query    当前查询第几页，取值范围为1-65535。默认值1。
  --page_size
    optional    integer    query    单页最大数量，取值范围为1-10000。page_size和page_number必须同时传值。默认值30。
  --start_date
    optional    integer    query    查询起始时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  --status
    optional    string    query    任务状态。 task_inprocess 表示任务处理中，task_done表示任务完成。
  --task_type
    optional    string    query    任务类型，refresh：刷新任务；preheating：预热任务
```

## 请求示例

1. 执行 `hcloud CDN ShowHistoryTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowHistoryTasks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_date": 1,
    "enterprise_project_id": "value",
    "file_type": "value",
    "order_field": "value",
    "order_type": "value",
    "page_number": 1,
    "page_size": 1,
    "start_date": 1,
    "status": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud CDN ShowHistoryTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总共的任务个数。
  tasks.[N].id
    string    任务id。
  tasks.[N].task_type
    string    任务的类型， 其值可以为refresh：刷新任务，或preheating：预热任务。
  tasks.[N].status
    string    刷新结果。task_done表示刷新成功  ，task_inprocess表示刷新中。
  tasks.[N].processing
    integer    处理中的url个数。
  tasks.[N].succeed
    integer    成功处理的url个数。
  tasks.[N].failed
    integer    处理失败的url个数。
  tasks.[N].total
    integer    url总数。
  tasks.[N].create_time
    integer    任务的创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  tasks.[N].file_type
    string    默认是文件file。file：文件,directory：目录。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "create_time": 1534240233215,
      "failed": 0,
      "file_type": "file",
      "id": "ff8080xxxxxxxxxxxxd816ff0128",
      "processing": 2,
      "status": "task_inprocess",
      "succeed": 0,
      "task_type": "refresh",
      "total": 2
    },
    {
      "create_time": 1534240219944,
      "failed": 0,
      "file_type": "file",
      "id": "ff8080xxxxxxxxxxx4fe64797",
      "processing": 1,
      "status": "task_inprocess",
      "succeed": 0,
      "task_type": "refresh",
      "total": 1
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
