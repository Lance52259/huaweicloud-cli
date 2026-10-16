# ListReportHistory

查询安全报告发送历史

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/report/history/{{report_profile_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_profile_id
    required    string    path    **参数解释**：
    安全报告模板ID，可以通过调用[查询安全报告模板列表接口]获得，通过返回值中的data.records.profile_id获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**：
    查询返回记录的数量限制
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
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
```

## 请求示例

1. 执行 `hcloud CFW ListReportHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListReportHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "report_profile_id": "value"
  },
  "query": {
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CFW ListReportHistory --cli-profile=profileName --cli-jsonInput=request.json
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
  data.records.[N].report_id
    string    **参数解释**：
    报告ID
    **取值范围**：
    不涉及
  data.records.[N].send_time
    integer    **参数解释**：
    发送时间
    **取值范围**：
    不涉及
  data.records.[N].statistic_period.end_time
    integer    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  data.records.[N].statistic_period.start_time
    integer    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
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
    "limit": 0,
    "offset": 0,
    "records": [
      {
        "report_id": "b5e342d5-6232-41a1-bed4-162965d43bb8",
        "send_time": 1751963401402,
        "statistic_period": {
          "end_time": 1751903999999,
          "start_time": 1751817600000
        }
      }
    ],
    "total": 27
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
