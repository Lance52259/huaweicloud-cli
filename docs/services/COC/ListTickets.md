# ListTickets

List ticket

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/{{ticket_type}}/list-tickets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ticket_type
    required    string    path    工单类型
  --contain_all
    optional    boolean    body    是否返回所有数据
  --contain_sub_ticket
    optional    boolean    body    是否包含子单
  --contain_total
    optional    boolean    body    是否返回总数
  --page
    optional    integer    body    当前页
  --per_page
    optional    integer    body    每页数量
  --sort_filter.field
    optional    string    body    字段名称
  --sort_filter.name
    optional    string    body    条件名称
  --sort_filter.operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --sort_filter.values.[N]
    optional    array<string>    body    搜索值
  --string_filters.[N].field
    optional    string    body    字段名称
  --string_filters.[N].name
    optional    string    body    条件名称
  --string_filters.[N].operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --string_filters.[N].values.[N]
    optional    array<string>    body    搜索值
  --ticket_types.[N]
    optional    array<string>    body    搜索的工单类型
```

## 请求示例

1. 执行 `hcloud COC ListTickets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListTickets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "contain_all": true,
    "contain_sub_ticket": true,
    "contain_total": true,
    "page": 1,
    "per_page": 1,
    "sort_filter": {
      "field": "value",
      "name": "value",
      "operator": "value",
      "values": [
        {}
      ]
    },
    "string_filters": [
      {
        "field": "value",
        "name": "value",
        "operator": "value",
        "values": [
          {}
        ]
      }
    ],
    "ticket_types": [
      {}
    ]
  },
  "path": {
    "ticket_type": "value"
  }
}
```

```bash
hcloud COC ListTickets --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    总数
  data.tickets.[N].issue_correlation_sla
    string    问题关联SLA。
  data.tickets.[N].level
    string    问题单级别。
  data.tickets.[N].root_cause_cloud_service
    string    问题单责任服务。
  data.tickets.[N].root_cause_type
    string    问题单根因分类。
  data.tickets.[N].current_cloud_service_id
    string    问题单服务。
  data.tickets.[N].issue_contact_person
    string    问题单接口人。
  data.tickets.[N].issue_version
    string    发现问题版本号。
  data.tickets.[N].source
    string    问题单来源。
  data.tickets.[N].commit_upload_attachment
    string    上传附件。
  data.tickets.[N].source_id
    string    问题单来源id。
  data.tickets.[N].enterprise_project
    string    问题单企业项目。
  data.tickets.[N].virtual_schedule_type
    string    问题单排班类型。
  data.tickets.[N].title
    string    问题单标题。
  data.tickets.[N].regions
    string    问题单region信息。
  data.tickets.[N].description
    string    问题单描述。
  data.tickets.[N].root_cause_comment
    string    问题单根因分析。
  data.tickets.[N].solution
    string    问题单解决方案。
  data.tickets.[N].regions_serch
    string    问题单区域搜索。
  data.tickets.[N].level_approve_config
    string    问题单级别审批配置。
  data.tickets.[N].suspension_approve_config
    string    问题单挂起审批配置。
  data.tickets.[N].handle_time
    integer    处理时长。
  data.tickets.[N].fount_time
    integer    发现时间。
  data.tickets.[N].is_common_issue
    boolean    是否共性问题。
  data.tickets.[N].is_need_change
    boolean    问题单是否需要变更。
  data.tickets.[N].is_enable_suspension
    boolean    问题单是否开启挂起。
  data.tickets.[N].is_start_process_async
    boolean    是否启动异步流程。
  data.tickets.[N].is_update_null
    boolean    是否重新提交空字段。
  data.tickets.[N].creator
    string    问题单创建人。
  data.tickets.[N].operator
    string    问题单操作人。
  data.tickets.[N].is_return_full_info
    boolean    是否返回所有字段信息。
  data.tickets.[N].is_start_process
    boolean    是否启动流程。
  data.tickets.[N].ticket_id
    string    问题单工单ID。
  data.tickets.[N].real_ticket_id
    string    问题单工单单号。
  data.tickets.[N].assignee
    string    问题单当前责任人。
  data.tickets.[N].participator
    string    问题单参与人。
  data.tickets.[N].work_flow_status
    string    问题单状态。
  data.tickets.[N].engine_error_msg
    string    流程状态。
  data.tickets.[N].baseline_status
    string    基线状态。
  data.tickets.[N].ticket_type
    string    工单类型。
  data.tickets.[N].phase
    string    问题单当前阶段信息。
  data.tickets.[N].sub_tickets.[N].change_ticket_id
    string    变更单单号。
  data.tickets.[N].sub_tickets.[N].change_ticket_id_sub
    string    变更子单单号。
  data.tickets.[N].sub_tickets.[N].whether_to_change
    boolean    是否需要变更。
  data.tickets.[N].sub_tickets.[N].is_deleted
    boolean    是否已删除。
  data.tickets.[N].sub_tickets.[N].id
    string    变更工单ID
  data.tickets.[N].sub_tickets.[N].main_ticket_id
    string    变更工单主键ID。
  data.tickets.[N].sub_tickets.[N].parent_ticket_id
    string    父级工单ID。
  data.tickets.[N].sub_tickets.[N].ticket_id
    string    问题单ID。
  data.tickets.[N].sub_tickets.[N].real_ticket_id
    string    问题单单号。
  data.tickets.[N].sub_tickets.[N].ticket_path
    string    工单路径。
  data.tickets.[N].sub_tickets.[N].target_value
    string    region信息。
  data.tickets.[N].sub_tickets.[N].target_type
    string    子单类型。
  data.tickets.[N].sub_tickets.[N].create_time
    integer    创建时间。
  data.tickets.[N].sub_tickets.[N].update_time
    integer    更新时间。
  data.tickets.[N].sub_tickets.[N].creator
    string    创单人。
  data.tickets.[N].sub_tickets.[N].operator
    string    操作人。
  data.tickets.[N].enum_data_list.[N].is_deleted
    boolean    是否已删除。
  data.tickets.[N].enum_data_list.[N].match_type
    string    匹配的枚举类型。
  data.tickets.[N].enum_data_list.[N].ticket_id
    string    当前工单ID。
  data.tickets.[N].enum_data_list.[N].real_ticket_id
    string    工单单号。
  data.tickets.[N].enum_data_list.[N].name_zh
    string    中文名称。
  data.tickets.[N].enum_data_list.[N].name_en
    string    英文名称。
  data.tickets.[N].enum_data_list.[N].biz_id
    string    枚举值对应的唯一id，当match_type为reference__base_config.User时，biz_id的值为操作用户唯一Id。
  data.tickets.[N].enum_data_list.[N].prop_id
    string    当前枚举值对应的类型。
  data.tickets.[N].enum_data_list.[N].model_id
    string    后台不同应用对应的模型id。
  data.tickets.[N].id
    string    主键uuid
  data.tickets.[N].meta_data_version
    integer    应用版本
  data.tickets.[N].update_time
    integer    更新时间。
  data.tickets.[N].create_time
    integer    创单时间戳。
  data.tickets.[N].is_deleted
    boolean    工单是否被删除。
  data.tickets.[N].ticket_type_id
    string    工单类型。
  data.tickets.[N]._form_info
    object    动作信息。
  data.count_results.[N]
    array<integer>    批量计数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "count_results": [
      0
    ],
    "tickets": [
      {
        "_form_info": {},
        "assignee": "5e65c4eb605642938d6457255f41daf5",
        "baseline_status": "issues_mgmt_draft",
        "commit_upload_attachment": "b7d346ca-5bbf-4163-bd17-1ebaae814b2a",
        "create_time": 1705025720537,
        "creator": "5e65c4eb605642938d6457255f41daf5",
        "current_cloud_service_id": "648b019409d3ba76cf5e4eb7",
        "description": "问题单描述",
        "engine_error_msg": "string",
        "enterprise_project": "d8122f7c-7bf3-47fd-a9e9-8f7511854e5b",
        "enum_data_list": [
          {
            "biz_id": "96d9d36ef5e74f7aa54122586d5df0d5",
            "is_deleted": false,
            "match_type": "reference__base_config.User",
            "model_id": "TicketInfo",
            "name_en": "Individuals",
            "name_zh": "个人",
            "prop_id": "virtual_schedule_type",
            "real_ticket_id": "ISU20250701162147017853726",
            "ticket_id": "73763727-55c4-42cd-922c-0dd6db3ea236"
          }
        ],
        "fount_time": 1705025720537,
        "handle_time": 1705025720537,
        "id": "53f8de3617b26fdcef78b76d98c3e06f",
        "is_common_issue": false,
        "is_deleted": false,
        "is_enable_suspension": false,
        "is_need_change": false,
        "is_return_full_info": false,
        "is_start_process": false,
        "is_start_process_async": false,
        "is_update_null": false,
        "issue_contact_person": "5e65c4eb605642938d6457255f41daf5",
        "issue_correlation_sla": "ISU20250624155318016689487",
        "issue_version": 123,
        "level": "issues_level_2000",
        "level_approve_config": "string",
        "meta_data_version": "1",
        "operator": "5e65c4eb605642938d6457255f41daf5",
        "participator": "5e65c4eb605642938d6457255f41daf5",
        "phase": "issues_phase_4000",
        "real_ticket_id": "ISU20250624155318016689487",
        "regions": "xxx",
        "regions_serch": "xxx",
        "root_cause_cloud_service": "648b019409d3ba76cf5e4eb7",
        "root_cause_comment": "根因分析情况",
        "root_cause_type": "issues_root_cause_type_4000",
        "solution": "title",
        "source": "issues_mgmt_associated_type_1000",
        "source_id": "IM202506241442480104061383",
        "sub_tickets": null,
        "suspension_approve_config": "string",
        "ticket_id": "ISU20250624155318016689487",
        "ticket_type": "issues_type_11000",
        "ticket_type_id": "issues_mgmt",
        "title": "title",
        "update_time": 1705025720537,
        "virtual_schedule_type": "issues_mgmt_virtual_schedule_type_2000",
        "work_flow_status": "issues_work_flow_status_12000"
      }
    ],
    "total": 0
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
