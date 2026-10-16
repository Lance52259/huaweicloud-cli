# ListWarRooms

查询租户区WarRoom信息列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/warrooms/list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --admin.[N]
    optional    array<string>    body    WarRoom管理员
  --current_users.[N]
    optional    array<string>    body    用户id
  --enterprise_project_ids.[N]
    optional    array<string>    body    企业项目id
  --impacted_application_ids.[N]
    optional    array<string>    body    影响应用id
  --incident_levels.[N]
    optional    array<string>    body    事件级别 多选
  --incident_num
    optional    string    body    事件单号 精确查询
  --limit
    optional    integer    body    limit
  --notification_level.[N]
    optional    array<string>    body    通报级别
  --occur_end_time
    optional    integer    body    发生结束时间
  --occur_start_time
    optional    integer    body    发生开始时间
  --offset
    optional    integer    body    查询数量
    最小值0
    最大值1000
  --recover_end_time
    optional    integer    body    恢复结束时间
  --recover_start_time
    optional    integer    body    恢复开始时间
  --region_code_list.[N]
    optional    array<string>    body    区域 多选
  --statistic_flag
    optional    boolean    body    是否统计,false 返回基本信息;true接口只返回统计结果：total_num,running_num,closed_num
  --status.[N]
    optional    array<string>    body    WarRoom状态
  --title
    optional    string    body    WarRoom名称 模糊查询
  --triggered_end_time
    optional    integer    body    拉起结束时间 默认当前时间
  --triggered_start_time
    optional    integer    body    拉起开始时间 默认前30天
  --war_room_num
    optional    string    body    WarRoom 单号 前端使用
  --war_room_nums.[N]
    optional    array<string>    body    WarRoom单号，当有这个筛选条件时，其他筛选条件忽略
```

## 请求示例

1. 执行 `hcloud COC ListWarRooms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListWarRooms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "admin": [
      {}
    ],
    "current_users": [
      {}
    ],
    "enterprise_project_ids": [
      {}
    ],
    "impacted_application_ids": [
      {}
    ],
    "incident_levels": [
      {}
    ],
    "incident_num": "value",
    "limit": 1,
    "notification_level": [
      {}
    ],
    "occur_end_time": 1,
    "occur_start_time": 1,
    "offset": 1,
    "recover_end_time": 1,
    "recover_start_time": 1,
    "region_code_list": [
      {}
    ],
    "statistic_flag": true,
    "status": [
      {}
    ],
    "title": "value",
    "triggered_end_time": 1,
    "triggered_start_time": 1,
    "war_room_num": "value",
    "war_room_nums": [
      {}
    ]
  }
}
```

```bash
hcloud COC ListWarRooms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.list.[N].id
    string    主键
  data.list.[N].title
    string    标题
  data.list.[N].admin
    string    WarRoom管理员
  data.list.[N].recover_member.[N]
    array<string>    恢复成员
  data.list.[N].recover_leader.[N]
    array<string>    主恢复责任人
  data.list.[N].incident.id
    string    主键
  data.list.[N].incident.incident_id
    string    事件id
  data.list.[N].incident.alarm_id
    string    告警id
  data.list.[N].incident.is_change_event
    boolean    是否变更事件
  data.list.[N].incident.source_id
    integer    源id
  data.list.[N].incident.failure_level
    string    事件级别
  data.list.[N].incident.incident_url
    string    事件单号链接
  data.list.[N].source
    string    事件来源
  data.list.[N].regions.[N].code
    string    主键
  data.list.[N].regions.[N].name
    string    名称
  data.list.[N].change_num
    string    变更单号
  data.list.[N].occur_time
    integer    开始时间
  data.list.[N].recover_time
    integer    故障恢复时间
  data.list.[N].fault_cause
    string    故障原因
  data.list.[N].create_time
    integer    添加时间
  data.list.[N].first_report_time
    integer    首次通报时间
  data.list.[N].recovery_notification_time
    integer    恢复通报时间
  data.list.[N].fault_impact
    string    故障影响
  data.list.[N].description
    string    WarRoom描述
  data.list.[N].circular_level
    string    通报级别 租户区同事件级别
  data.list.[N].war_room_status.id
    string    枚举值id
  data.list.[N].war_room_status.name_zh
    string    枚举值中文名
  data.list.[N].war_room_status.name_en
    string    枚举值英文名
  data.list.[N].war_room_status.type
    string    枚举类型
  data.list.[N].impacted_application.[N].id
    string    主键
  data.list.[N].impacted_application.[N].name
    string    名字
  data.list.[N].processing_duration
    integer    处理时长(分钟)
  data.list.[N].restoration_duration
    integer    恢复时长(分钟)
  data.list.[N].war_room_num
    string    WarRoom单号
  data.list.[N].enterprise_project_id
    string    企业项目id
  data.total
    integer    总数
  data.running_num
    integer    进行中WarRoom总数
  data.closed_num
    integer    已关闭WarRoom总数
  data.total_num
    integer    WarRoom总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
