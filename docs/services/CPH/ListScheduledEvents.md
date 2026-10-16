# ListScheduledEvents

查询服务器计划事件列表

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/scheduled-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    optional    string    query    计划事件id。
  --limit
    optional    integer    query    每页返回的事件个数。取值范围：1~100（默认值为10）
  --marker
    optional    string    query    分页标记。从marker指定的下一条数据开始查询。
  --publish_since
    optional    string    query    事件发布开始时间，按照时间范围过滤。
  --publish_until
    optional    string    query    事件发布结束时间，按照时间范围过滤。
  --server_id
    optional    string    query    云手机服务器的唯一标识。
  --state
    optional    array<string>    query    计划事件状态。支持多值查询过滤。 取值范围：
    inquiring: 待授权、
    scheduled：待执行、
    executing：执行中、
    completed：执行成功、
    failed：执行失败、
    canceled：取消
  --type
    optional    array<string>    query    计划事件类型。支持多值查询过滤。取值范围：
    localdisk-recovery：本地盘换盘、
    system-maintenance：系统维护
```

## 请求示例

1. 执行 `hcloud CPH ListScheduledEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListScheduledEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_id": "value",
    "limit": 1,
    "marker": "value",
    "publish_since": "value",
    "publish_until": "value",
    "server_id": "value",
    "state": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud CPH ListScheduledEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  count
    integer    计划事件总数。
  scheduled_events.[N].event_id
    string    计划事件唯一标识，不超过36个字节
  scheduled_events.[N].server_id
    string    云手机服务器的唯一标识，不超过32个字节。
  scheduled_events.[N].server_name
    string    云手机服务器名称， 不超过65字符，只支持英文字母、数字、汉字、下划线和中划线。
  scheduled_events.[N].server_model_name
    string    云手机服务器规格名称，不超过64个字节。
  scheduled_events.[N].server_state
    integer    服务器状态。
    - 0、1、3、4：创建中
    - 2：异常
    - 5：正常
    - 8：冻结
    - 10：关机
    - 11：关机中
    - 12：关机失败
    - 13：开机中
  scheduled_events.[N].type
    string    计划事件类型，取值范围： localdisk-recovery：本地盘换盘、 system-maintenance：系统维护
  scheduled_events.[N].authorization_type
    string    授权类型，取值范围：maintenance：授权维修、redeploy：授权重部署
  scheduled_events.[N].state
    string    计划事件状态， 取值范围： inquiring: 待授权、 scheduled：待执行、 executing：执行中、 completed：执行成功、 failed：执行失败、 canceled：取消
  scheduled_events.[N].publish_time
    string    事件发布时间
  scheduled_events.[N].start_time
    string    事件开始时间
  scheduled_events.[N].finish_time
    string    事件完成时间
  scheduled_events.[N].not_before
    string    计划执行开始时间
  scheduled_events.[N].not_after
    string    计划执行完成时间
  scheduled_events.[N].not_before_deadline
    string    计划执行开始时间deadline
  scheduled_events.[N].description
    string    计划事件描述
  page_info.next_marker
    string    返回下一页查询地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "page_info": {
    "next_marker": "MTEzMzA2MTgtOWI3Mi00OTkxLWIxYWEtNDJjNmQyZDZiZWFjIzE3ODA4MDE1NjMwMDA"
  },
  "request_id": "039061fe179d479d4b13ca668ed6b75b",
  "scheduled_events": [
    {
      "authorization_type": null,
      "description": "{\"en-us\":\"Local disks are faulty\",\"zh-cn\":\"本地盘故障\"}",
      "event_id": "a7cc9295-b102-4673-a8fe-6374ac9aca4c",
      "finish_time": null,
      "not_after": null,
      "not_before": null,
      "not_before_deadline": "2026-07-07T08:01:18Z",
      "publish_time": "2026-06-07T08:01:18Z",
      "server_id": "3b814471f9c448ba8b0e44fff6a33222",
      "server_model_name": "physical.rx1.xlarge",
      "server_name": "cph-rx1自动化测试-ql勿删-1",
      "server_state": 5,
      "start_time": null,
      "state": "inquiring",
      "type": "localdisk-recovery"
    },
    {
      "authorization_type": "redeploy",
      "description": "{\"en-us\":\"As being affected by underlying hardware or system OM, ECSs will be repaired\",\"zh-cn\":\"由于底层硬件、系统运维等影响,实例在计划时间维修\"}",
      "event_id": "11330618-9b72-4991-b1aa-42c6d2d6beac",
      "finish_time": "2026-06-07T03:41:00Z",
      "not_after": null,
      "not_before": "2026-06-07T03:08:12Z",
      "not_before_deadline": "2026-07-07T03:06:03Z",
      "publish_time": "2026-06-07T03:06:03Z",
      "server_id": "a6dac71bff444df480050ac9f4d8ac3d",
      "server_model_name": "physical.rx2.32xlarge.4.dedicated",
      "server_name": "cph-ql-变更服务器测试-勿动-1-1",
      "server_state": 2,
      "start_time": "2026-06-07T03:09:03Z",
      "state": "failed",
      "type": "system-maintenance"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
