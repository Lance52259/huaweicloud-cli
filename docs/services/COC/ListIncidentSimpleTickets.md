# ListIncidentSimpleTickets

该接口可分页查询到事件单列表信息，分页参数为limit与offset。该接口不支持对事件单进行除分页参数外的条件过滤，且返回的列表字段相对简单，只有事件单标题、事件单单号、描述信息、工单状态、事件级别、企业项目ID、事件单来源、创建人及责任人。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/incident-tickets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    列表查询接口分页参数，表示一页查询多少条数据，该值需大于等于1且为整数，表示分页查询时每一页最多查到的数量。
  --offset
    optional    integer    query    列表查询接口分页参数，表示当前查询第几页，1表示查询第一页。
```

## 请求示例

```bash
hcloud COC ListIncidentSimpleTickets --cli-profile=profileName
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
  data.total
    integer    查询到的事件单总数量
  data.IncidentSimpleTicketInfos.[N].title
    string    事件单标题
  data.IncidentSimpleTicketInfos.[N].ticket_id
    string    事件单单号
  data.IncidentSimpleTicketInfos.[N].description
    string    事件单描述
  data.IncidentSimpleTicketInfos.[N].status
    string    事件状态
    参考：枚举 [事件状态](coc_api_04_03_001_006.xml) incident_status
  data.IncidentSimpleTicketInfos.[N].level
    string    事件级别
    参考：枚举 [事件级别](coc_api_04_03_001_006.xml) incident_level
  data.IncidentSimpleTicketInfos.[N].enterprise_project
    string    企业项目ID
  data.IncidentSimpleTicketInfos.[N].source
    string    单据来源
    参考：枚举 [事件来源](coc_api_04_03_001_006.xml) incident_source
  data.IncidentSimpleTicketInfos.[N].creator
    string    创建人工号
  data.IncidentSimpleTicketInfos.[N].assignee.[N]
    array<string>    当前责任人，可能存在多个责任人使用列表展示，内容为责任人用户ID信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "IncidentSimpleTicketInfos": [
      {
        "assignee": [
          "001427162ad8453ba6678d7cdb36bb59"
        ],
        "creator": "653989085ba7487184d7cf219b8aa51e",
        "description": "incident description",
        "enterprise_project": "0",
        "level": "level_50",
        "source": "incident_source_manual",
        "status": "INCIDENT_STATUS_TRIGGERED",
        "ticket_id": "IM202506091611180193863384",
        "title": "incident title"
      }
    ],
    "total": 1
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": null,
  "error_code": "GOM.00007256",
  "error_msg": "参数错误",
  "provider_code": 49
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
