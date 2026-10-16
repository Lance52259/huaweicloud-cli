# ListScheduleTasks

查询定时任务列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/schedule-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    查询任务创建的结束时间，“start_time”有值时，“end_time”必选。格式为UTC时间戳。
  --instance_id
    optional    string    query    实例id，按实例id过滤。
  --instance_name
    optional    string    query    实例名称，按实例名称过滤。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为50。
  --offset
    optional    integer    query    索引位置，偏移量。
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --start_time
    optional    string    query    查询任务创建的开始时间，“start_time”有值时，“end_time”必选。格式为UTC时间戳。
  --status
    optional    string    query    任务状态，按任务状态过滤。
    Initing:初始化中
    Pending:挂起
    Running:运行中
    Completed:已完成
    Failed:已失败
    Unauthorized:未授权
    Canceled:已取消
```

## 请求示例

1. 执行 `hcloud RDS ListScheduleTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListScheduleTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud RDS ListScheduleTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schedule_task": [
    {
      "create_time": "2020-07-15T07:46:10+0000",
      "datastore_type": "mysql",
      "end_time": "2020-07-15T09:46:10+0000",
      "id": "676e9f17f9b74289883a44a47b8101f5",
      "instance_id": "4d00c7e9d22145deb889937a72b59c8ein01",
      "instance_name": "rds-local-scale",
      "instance_status": "ACTIVE",
      "name": "RESIZE_FLAVOR_SWITCH",
      "order": "1",
      "project_id": "54623db08b174c858ba779d2aa7923a3",
      "start_time": "2020-07-15T08:46:10+0000",
      "status": "Initing",
      "volume_type": "LOCALSSD"
    },
    {
      "create_time": "2020-07-15T07:46:10+0000",
      "datastore_type": "mysql",
      "end_time": "2020-07-15T09:46:10+0000",
      "id": "5ed6a9e95f2747f7bac1b5899ddd1316",
      "instance_id": "3d2929b2c7ea4fe9bd27f21061d037ccin01",
      "instance_name": "rds-zfs-test-56-44",
      "instance_status": "ACTIVE",
      "name": "RESIZE_FLAVOR",
      "order": "1",
      "project_id": "54623db08b174c858ba779d2aa7923a3",
      "start_time": "2020-07-15T08:46:10+0000",
      "status": "Canceled",
      "target_config": {
        "cpu": "4",
        "flavor": "rds.mysql.n1.xlarge.2",
        "mem": "8"
      },
      "volumeType": "CLOUDSSD"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
