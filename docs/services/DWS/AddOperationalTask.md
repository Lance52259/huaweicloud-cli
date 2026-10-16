# AddOperationalTask

新增调度任务。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks`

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
  --task_info.category
    optional    string    body    **参数解释**：
    分类信息。
    **默认取值**：
    Vacuum
  --task_info.description
    optional    string    body    **参数解释**：
    描述信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_info.end_time
    optional    string    body    **参数解释**：
    结束时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    非null。
    **默认取值**：
    不涉及。
  --task_info.priority.[N].database_name
    optional    string    body    **参数解释**：
    数据库名称。
    **默认取值**：
    不涉及。
  --task_info.priority.[N].schema_name
    optional    string    body    **参数解释**：
    模式名。
    **默认取值**：
    不涉及。
  --task_info.priority.[N].table_name
    optional    string    body    **参数解释**：
    表名。
    **默认取值**：
    不涉及。
  --task_info.start_time
    optional    string    body    **参数解释**：
    开始时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_info.task_name
    optional    string    body    **参数解释**：
    任务名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    非null。
    **默认取值**：
    不涉及。
  --task_info.time_zone
    optional    string    body    **参数解释**：
    时区偏移信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    -2659~+2459
    **默认取值**：
    不涉及。
  --task_info.type
    optional    string    body    **参数解释**：
    任务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    Date：单次型任务；
    Window：周期型任务；
    **默认取值**：
    不涉及。
  --task_info.vacuum_mode
    optional    string    body    **参数解释**：
    任务模式。
    **约束限制**：
    不涉及。
    **取值范围**：
    非null。
    **默认取值**：
    不涉及。
  --task_info.vacuum_priority
    optional    string    body    **参数解释**：
    优先级。
    **约束限制**：
    不涉及。
    **取值范围**：
    非null。
    **默认取值**：
    不涉及。
  --task_info.vacuum_retrieving_space
    optional    string    body    **参数解释**：
    目标表可回收空间。
    **约束限制**：
    不涉及。
    **取值范围**：
    非null。
    **默认取值**：
    不涉及。
  --task_info.vacuum_target
    optional    string    body    **参数解释**：
    自动Vacuum目标。
    **约束限制**：
    不涉及。
    **取值范围**：
    user_vacuumfull：用户表VacuumFull；
    system_vacuum：系统表VacuumFull；
    **默认取值**：
    不涉及。
  --task_info.vacuum_threshold
    optional    string    body    **参数解释**：
    膨胀率，单位为百分比。
    **约束限制**：
    不涉及。
    **取值范围**：
    建议设置为当前集群空间使用率+10%，且最大不超过80%。
    **默认取值**：
    不涉及。
  --task_info.white_list.[N].date_end
    optional    string    body    **参数解释**：
    结束时间，如：08:00:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_info.white_list.[N].date_start
    optional    string    body    **参数解释**：
    开始时间，如：04:00:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_info.white_list.[N].date_type
    optional    string    body    **参数解释**：
    日期类型，如每月1号执行则为1th。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS AddOperationalTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS AddOperationalTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "task_info": {
      "category": "value",
      "description": "value",
      "end_time": "value",
      "priority": [
        {
          "database_name": "value",
          "schema_name": "value",
          "table_name": "value"
        }
      ],
      "start_time": "value",
      "task_name": "value",
      "time_zone": "value",
      "type": "value",
      "vacuum_mode": "value",
      "vacuum_priority": "value",
      "vacuum_retrieving_space": "value",
      "vacuum_target": "value",
      "vacuum_threshold": "value",
      "white_list": [
        {
          "date_end": "value",
          "date_start": "value",
          "date_type": "value"
        }
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS AddOperationalTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
