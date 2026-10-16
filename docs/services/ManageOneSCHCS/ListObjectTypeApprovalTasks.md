# ListObjectTypeApprovalTasks

查询指定的审批对象审批任务列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/approval/v3.0/tasks/object/{{object_type}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --object_type
    required    string    path    审批对象的类型。1~64个字符。
  --applicant_name
    optional    string    query    审批申请人名称。1~128个字符。
  --end_time
    optional    string    query    审批任务创建时间，结束值，utc时间，单位为毫秒数。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --object_id
    optional    string    query    审批对象的ID。1~36个字符。
  --operate_type
    optional    string    query    审批任务的操作类型，1~64个字符。
  --service_type
    optional    string    query    审批任务对应的服务类型，1~36个字符。
  --sort_dir
    optional    string    query    排序方式：asc 升序, desc 降序
  --sort_key
    optional    string    query    排序字段
  --start
    optional    string    query    分页查询，起始值，0~1000000，默认值：0。
  --start_time
    optional    string    query    审批任务创建时间，起始值，utc时间，单位为毫秒数。
  --status
    optional    string    query    审批任务的状态：审批中、已审批。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListObjectTypeApprovalTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListObjectTypeApprovalTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "object_type": "value"
  },
  "query": {
    "applicant_name": "value",
    "end_time": "value",
    "limit": "value",
    "object_id": "value",
    "operate_type": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListObjectTypeApprovalTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_time": "2022-02-12 02:17:10.857",
  "tasks": [
    {
      "applicant_id": "dce9409e633149568d166c407e4f480d",
      "applicant_name": "xxx_admin",
      "approval_parameter_mode": "",
      "attachment_params": "",
      "create_time": 1739156129921,
      "current_handler_id": "9322beef0fe44f82845dd1963ac00891",
      "current_handler_name": "bss_admin",
      "current_step_id": 1,
      "current_task_ids": "c5589a6a-bec8-4267-b1f9-85e33b446133",
      "id": "9f4e14d6-adee-4993-9f61-577c7752fdb6",
      "last_approv_time": 1739156129921,
      "object_id": "20250210025529627421778",
      "object_type": "order",
      "operate_type": "modify",
      "process_engine_task_id": "20250210105529900743",
      "process_id": "72561291-6fb7-427a-8181-2e74fa84f554",
      "process_instance_id": "b7a9c314-af0b-425a-969f-336d7e518358",
      "process_type": "custom",
      "region_id": "0",
      "service_type": "vdc",
      "status": "approving",
      "task_define_ids": "Activity_0nddgl2"
    }
  ],
  "total": 90
}
```

## 常见错误码

该云服务暂无内置错误码数据。
