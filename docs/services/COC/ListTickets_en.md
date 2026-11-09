# ListTickets

List ticket

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/{{ticket_type}}/list-tickets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_type
    required    string    path    ticket type
  --contain_all
    optional    boolean    body    Whether to return all data
  --contain_sub_ticket
    optional    boolean    body    Whether to include sub-orders
  --contain_total
    optional    boolean    body    Whether to return total count
  --page
    optional    integer    body    Current page
  --per_page
    optional    integer    body    Items per page
  --sort_filter.field
    optional    string    body    field name.
  --sort_filter.name
    optional    string    body    condition name
  --sort_filter.operator
    optional    string    body    operator in/like/startwith/endwith/=/! = / > / < etc.
  --sort_filter.values.[N]
    optional    array<string>    body    search value
  --string_filters.[N].field
    optional    string    body    field name.
  --string_filters.[N].name
    optional    string    body    condition name
  --string_filters.[N].operator
    optional    string    body    operator in/like/startwith/endwith/=/! = / > / < etc.
  --string_filters.[N].values.[N]
    optional    array<string>    body    search value
  --ticket_types.[N]
    optional    array<string>    body    Work order type to search
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListTickets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListTickets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contain_all": true,
    "contain_sub_ticket": true,
    "contain_total": true,
    "page": 0,
    "per_page": 0,
    "sort_filter": {
      "field": "title",
      "name": "title_like",
      "operator": "in",
      "values": [
        {}
      ]
    },
    "string_filters": [
      {
        "field": "title",
        "name": "title_like",
        "operator": "in",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListTickets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.total
    integer    Total count
  data.tickets.[N].issue_correlation_sla
    string    Correlation Sla
  data.tickets.[N].level
    string    Ticket level
  data.tickets.[N].root_cause_cloud_service
    string    Cloud Service ID.
  data.tickets.[N].root_cause_type
    string    root cause type
  data.tickets.[N].current_cloud_service_id
    string    Owning application ID
  data.tickets.[N].issue_contact_person
    string    issue contact person ID
  data.tickets.[N].issue_version
    string    Issue version
  data.tickets.[N].source
    string    Ticket source
  data.tickets.[N].commit_upload_attachment
    string    ticket related attachment
  data.tickets.[N].source_id
    string    Issue source id
  data.tickets.[N].enterprise_project
    string    Enterprise project ID
  data.tickets.[N].virtual_schedule_type
    string    Virtual schedule type
  data.tickets.[N].title
    string    Title
  data.tickets.[N].regions
    string    Region ID.
  data.tickets.[N].description
    string    description
  data.tickets.[N].root_cause_comment
    string    root cause analysis
  data.tickets.[N].solution
    string    Issue solutions
  data.tickets.[N].regions_serch
    string    Regions to be search.
  data.tickets.[N].level_approve_config
    string    Ticket level approve config.
  data.tickets.[N].suspension_approve_config
    string    Suspension approve config
  data.tickets.[N].handle_time
    integer    Handle time.
  data.tickets.[N].fount_time
    integer    Fount time
  data.tickets.[N].is_common_issue
    boolean    Is common issue.
  data.tickets.[N].is_need_change
    boolean    Is need change.
  data.tickets.[N].is_enable_suspension
    boolean    Whether to enable suspension
  data.tickets.[N].is_start_process_async
    boolean    Whether to asynchronously start process
  data.tickets.[N].is_update_null
    boolean    Whether to resubmit empty fields.
  data.tickets.[N].creator
    string    creator
  data.tickets.[N].operator
    string    operator
  data.tickets.[N].is_return_full_info
    boolean    Whether to return all fields.
  data.tickets.[N].is_start_process
    boolean    Whether to start the process.
  data.tickets.[N].ticket_id
    string    ticket id
  data.tickets.[N].real_ticket_id
    string    real ticket id
  data.tickets.[N].assignee
    string    assignee
  data.tickets.[N].participator
    string    participator
  data.tickets.[N].work_flow_status
    string    work flow status
  data.tickets.[N].engine_error_msg
    string    engine error msg
  data.tickets.[N].baseline_status
    string    baseline_status
  data.tickets.[N].ticket_type
    string    ticket_type
  data.tickets.[N].phase
    string    phase
  data.tickets.[N].sub_tickets.[N].change_ticket_id
    string    change ticket id
  data.tickets.[N].sub_tickets.[N].change_ticket_id_sub
    string    change ticket sub id
  data.tickets.[N].sub_tickets.[N].whether_to_change
    boolean    whether to change
  data.tickets.[N].sub_tickets.[N].is_deleted
    boolean    is deleted
  data.tickets.[N].sub_tickets.[N].id
    string    ticket uuid
  data.tickets.[N].sub_tickets.[N].main_ticket_id
    string    main ticket id
  data.tickets.[N].sub_tickets.[N].parent_ticket_id
    string    parent ticket id
  data.tickets.[N].sub_tickets.[N].ticket_id
    string    ticket id
  data.tickets.[N].sub_tickets.[N].real_ticket_id
    string    real ticket id
  data.tickets.[N].sub_tickets.[N].ticket_path
    string    ticket path
  data.tickets.[N].sub_tickets.[N].target_value
    string    target value
  data.tickets.[N].sub_tickets.[N].target_type
    string    target type
  data.tickets.[N].sub_tickets.[N].create_time
    integer    create time
  data.tickets.[N].sub_tickets.[N].update_time
    integer    update time
  data.tickets.[N].sub_tickets.[N].creator
    string    creator
  data.tickets.[N].sub_tickets.[N].operator
    string    operator
  data.tickets.[N].enum_data_list.[N].is_deleted
    boolean    Whether to delete
  data.tickets.[N].enum_data_list.[N].match_type
    string    Matching method
  data.tickets.[N].enum_data_list.[N].ticket_id
    string    Ticket id
  data.tickets.[N].enum_data_list.[N].real_ticket_id
    string    Real ticket id
  data.tickets.[N].enum_data_list.[N].name_zh
    string    Chinese name
  data.tickets.[N].enum_data_list.[N].name_en
    string    English name
  data.tickets.[N].enum_data_list.[N].biz_id
    string    Unique ID.
  data.tickets.[N].enum_data_list.[N].prop_id
    string    Field ID
  data.tickets.[N].enum_data_list.[N].model_id
    string    Model ID.
  data.tickets.[N].id
    string    id
  data.tickets.[N].meta_data_version
    integer    meta data version
  data.tickets.[N].update_time
    integer    update time
  data.tickets.[N].create_time
    integer    create time
  data.tickets.[N].is_deleted
    boolean    is deleted
  data.tickets.[N].ticket_type_id
    string    ticket type id
  data.tickets.[N]._form_info
    object    Form info.
  data.count_results.[N]
    array<integer>    Batch counting
```

## Output Examples

### Successful response example (HTTP 200)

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
        "baseline_status": "issues mgmt draft",
        "commit_upload_attachment": "b7d346ca-5bbf-4163-bd17-1ebaae814b2a",
        "create_time": 1705025720537,
        "creator": "5e65c4eb605642938d6457255f41daf5",
        "current_cloud_service_id": "648b019409d3ba76cf5e4eb7",
        "description": "description",
        "engine_error_msg": "string",
        "enterprise_project": "d8122f7c-7bf3-47fd-a9e9-8f7511854e5b",
        "enum_data_list": [
          {
            "biz_id": "96d9d36ef5e74f7aa54122586d5df0d5",
            "is_deleted": false,
            "match_type": "reference__base_config.User",
            "model_id": "TicketInfo",
            "name_en": "Individuals",
            "name_zh": "indifiduals",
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
        "root_cause_comment": "root_cause_comment",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
