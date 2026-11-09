# UpdateSchedule

更新时间表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/schedule/{{schedule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --schedule_id
    required    string    path    **参数解释**：
    时间表ID，可以通过调用[查询时间表列表接口]获得，通过返回值中的data.records.schedule_id获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    时间表名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --object_id
    required    string    body    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，注意type为0的为互联网边界防护对象id，type为1的为VPC边界防护对象id。
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --absolute.end_time
    optional    integer    body    **参数解释**：
    绝对计划结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    时间戳（毫秒级）
    **默认取值**：
    不涉及
  --absolute.start_time
    optional    integer    body    **参数解释**：
    绝对计划开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    时间戳（毫秒级）
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    时间表描述
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodic.[N].end_time
    optional    string    body    **参数解释**：
    周期计划结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodic.[N].end_week
    optional    integer    body    **参数解释**：
    每周周期计划结束日
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodic.[N].start_time
    optional    string    body    **参数解释**：
    周期计划开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodic.[N].start_week
    optional    integer    body    **参数解释**：
    每周周期计划开始日
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodic.[N].type
    optional    integer    body    **参数解释**：
    周期计划类型
    **约束限制**：
    不涉及
    **取值范围**：
    0：每天
    1：每周的某几天
    2：每周的一段时间
    **默认取值**：
    不涉及
  --periodic.[N].week_mask.[N]
    optional    array<integer>    body    **参数解释**：
    每周的某几天
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW UpdateSchedule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateSchedule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "absolute": {
      "end_time": 0,
      "start_time": 0
    },
    "description": "string",
    "name": "string",
    "object_id": "string",
    "periodic": [
      {
        "end_time": "15:24:00",
        "end_week": 0,
        "start_time": "12:24:00",
        "start_week": 0,
        "type": 0,
        "week_mask": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "schedule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW UpdateSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    时间表ID
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    名称
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "3ed296c8-96f7-4a6d-a1f8-746d4a8f867a",
    "name": "test"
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
