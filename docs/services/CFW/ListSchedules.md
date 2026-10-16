# ListSchedules

查询时间表列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schedules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**：
    查询返回记录的数量限制
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --object_id
    required    string    query    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志ID，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，注意type为0的为互联网边界防护对象ID，type为1的为VPC边界防护对象ID。
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量，表示查询该偏移量后面的记录
    **约束限制**：
    不涉及
    **取值范围**：
    0 - 1024
    **默认取值**：
    不涉及
  --desc
    optional    string    query    **参数解释**：
    时间表描述
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    optional    string    query    **参数解释**：
    时间表名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListSchedules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListSchedules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desc": "value",
    "limit": 1,
    "name": "value",
    "object_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud CFW ListSchedules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    数量限制
    **取值范围**：
    不涉及
  data.offset
    integer    **参数解释**：
    偏移量
    **取值范围**：
    不涉及
  data.records.[N].schedule_id
    string    **参数解释**：
    时间表ID
    **取值范围**：
    不涉及
  data.records.[N].name
    string    **参数解释**：
    时间表名称
    **取值范围**：
    不涉及
  data.records.[N].description
    string    **参数解释**：
    时间表描述
    **取值范围**：
    不涉及
  data.records.[N].ref_count
    integer    **参数解释**：
    引用次数
    **取值范围**：
    不涉及
  data.records.[N].periodic.[N].type
    integer    **参数解释**：
    周期计划类型
    **取值范围**：
    0：每天
    1：每周的某几天
    2：每周的一段时间
  data.records.[N].periodic.[N].start_time
    string    **参数解释**：
    周期计划开始时间
    **取值范围**：
    不涉及
  data.records.[N].periodic.[N].end_time
    string    **参数解释**：
    周期计划结束时间
    **取值范围**：
    不涉及
  data.records.[N].periodic.[N].week_mask.[N]
    array<integer>    **参数解释**：
    每周的某几天
    **取值范围**：
    不涉及
  data.records.[N].periodic.[N].start_week
    integer    **参数解释**：
    每周周期计划开始日
    **取值范围**：
    不涉及
  data.records.[N].periodic.[N].end_week
    integer    **参数解释**：
    每周周期计划结束日
    **取值范围**：
    不涉及
  data.records.[N].absolute.start_time
    string    **参数解释**：
    绝对计划开始时间
    **取值范围**：
    不涉及
  data.records.[N].absolute.end_time
    string    **参数解释**：
    绝对计划结束时间
    **取值范围**：
    不涉及
  data.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 2,
    "offset": 0,
    "records": [
      {
        "absolute": {
          "end_time": 1756365845000,
          "start_time": 1752909841782
        },
        "description": "",
        "name": "dfsaasf",
        "periodic": [],
        "ref_count": 0,
        "schedule_id": "4cf990c4-e71c-4540-8852-06693b76f15b"
      },
      {
        "absolute": {},
        "description": "",
        "name": "fdsf",
        "periodic": [
          {
            "end_time": "23:59:59",
            "start_time": "00:00:00",
            "type": 0
          }
        ],
        "ref_count": 0,
        "schedule_id": "8e8bb0b6-bd4b-4970-affe-1fd277d7520f"
      }
    ],
    "total": 2
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
