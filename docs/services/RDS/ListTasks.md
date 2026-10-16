# ListTasks

查询即时任务列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tasklist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    任务的结束时间，按时间范围进行过滤，“start_time”有值时，“end_time”必选。格式为UTC时间戳。
  --id
    optional    string    query    任务ID，按任务ID过滤。
  --instance_id
    optional    string    query    实例ID，按实例ID过滤。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为50。
  --name
    optional    string    query    任务名称，按任务名称称过滤。
  --offset
    optional    integer    query    索引位置，偏移量。
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --order_id
    optional    string    query    订单ID，按订单ID过滤。
  --start_time
    optional    string    query    任务的创建时间，按时间范围进行过滤，“start_time”有值时，“end_time”必选。格式为UTC时间戳。
  --status
    optional    string    query    任务状态，按任务状态过滤。
    Running:运行中
    Completed:已完成
    Failed:已失败
```

## 请求示例

1. 执行 `hcloud RDS ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "id": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_id": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud RDS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    "RestoreSqlserverInInstance"
  ],
  "tasks": [
    {
      "create_time": "2020-07-15T07:46:10+0000",
      "end_time": "2020-07-15T09:46:10+0000",
      "id": "676e9f17f9b74289883a44a47b8101f5",
      "instance_id": "4d00c7e9d22145deb889937a72b59c8ein01",
      "instance_name": "rds-local-scale",
      "instance_status": "FAILED",
      "name": "RestoreSqlserverInInstance",
      "order_id": "CS2506041000FOJXC",
      "process": "",
      "status": "Completed"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
