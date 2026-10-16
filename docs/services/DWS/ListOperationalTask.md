# ListOperationalTask

查询运维任务列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页查询，每页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0
    **默认取值**：
    0
  --time_zone
    optional    string    query    **参数解释**：
    时区偏移量，默认为UTC时间（0偏移），即+0000。
    **约束限制**：
    不涉及。
    **取值范围**：
    -2359~+2359
    **默认取值**：
    +0000
  --type
    optional    string    query    **参数解释**：
    任务类型。
    **约束限制**：
    仅支持两种值。
    **取值范围**：
    Date：单次型任务；
    Window：周期型任务；
    **默认取值**：
    无。
```

## 请求示例

1. 执行 `hcloud DWS ListOperationalTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListOperationalTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "time_zone": "value",
    "type": "value"
  }
}
```

```bash
hcloud DWS ListOperationalTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    总条数。
    **默认取值**：
    大于等于0。
  data.[N].category
    string    **参数解释**：
    分类。
    **默认取值**：
    VacuumFull
  data.[N].description
    string    **参数解释**：
    描述信息。
    **默认取值**：
    不涉及。
  data.[N].type
    string    **参数解释**：
    任务类型。
    **默认取值**：
    Window：周期型任务；
    Date：单次型任务；
  data.[N].task_id
    string    **参数解释**：
    任务ID。
    **默认取值**：
    不涉及。
  data.[N].task_name
    string    **参数解释**：
    任务名称。
    **默认取值**：
    不涉及。
  data.[N].start_time
    string    **参数解释**：
    任务开始时间。
    **默认取值**：
    不涉及。
  data.[N].end_time
    string    **参数解释**：
    任务结束时间。
    **默认取值**：
    不涉及。
  data.[N].white_list.[N].date_type
    string    **参数解释**：
    日期类型，如每月1号执行则为1th。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  data.[N].white_list.[N].date_start
    string    **参数解释**：
    开始时间，如：04:00:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  data.[N].white_list.[N].date_end
    string    **参数解释**：
    结束时间，如：08:00:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  data.[N].vacuum_mode
    string    **参数解释**：
    任务模式。
    **默认取值**：
    manual：指定目标；
    auto：自动；
  data.[N].vacuum_target
    string    **参数解释**：
    自动Vacuum目标。
    **默认取值**：
    user_vacuumfull：用户表VacuumFull；
    system_vacuum：系统表VacuumFull；
  data.[N].is_paused
    integer    **参数解释**：
    是否暂停。
    **默认取值**：
    0：否；
    1：是；
  data.[N].vacuum_threshold
    string    **参数解释**：
    膨胀率，单位为百分比。
    **默认取值**：
    不涉及。
  data.[N].vacuum_retrieving_space
    string    **参数解释**：
    目标表可回收空间。
    **默认取值**：
    不涉及。
  data.[N].vacuum_priority.[N].database_name
    string    **参数解释**：
    数据库名称。
    **默认取值**：
    不涉及。
  data.[N].vacuum_priority.[N].schema_name
    string    **参数解释**：
    模式名。
    **默认取值**：
    不涉及。
  data.[N].vacuum_priority.[N].table_name
    string    **参数解释**：
    表名。
    **默认取值**：
    不涉及。
  data.[N].time_zone
    string    **参数解释**：
    时区信息。
    **默认取值**：
    一般为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "category": "VacuumFull",
      "description": "desc",
      "end_time": "2026-01-01T00:00:00Z",
      "is_paused": 0,
      "start_time": "2025-12-31T20:00:00Z",
      "task_id": "VacuumFull_68FCLmSTSScb87zWrxEFZ",
      "task_name": "test1",
      "time_zone": null,
      "type": "Window",
      "vacuum_mode": "manual",
      "vacuum_priority": [
        {
          "database_name": null,
          "schema_name": "public",
          "table_name": "a"
        }
      ],
      "vacuum_retrieving_space": "",
      "vacuum_target": "",
      "vacuum_threshold": "",
      "white_list": [
        {
          "date_end": "23:59:59",
          "date_start": "20:00:00",
          "date_type": "31th"
        },
        {
          "date_end": "00:00:00",
          "date_start": "00:00:00",
          "date_type": "1th"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
