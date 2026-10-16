# ShowTicketInfo

Get Ticket info by id.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/{{ticket_type}}/tickets/{{ticket_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ticket_id
    required    string    path    ID of Ticket
  --ticket_type
    required    string    path    Ticket type
```

## Examples

```bash
hcloud COC ShowTicketInfo --cli-profile=profileName --ticket_id=value --ticket_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.issue_correlation_sla
    string    Correlation Sla
  data.level
    string    Ticket level
  data.root_cause_cloud_service
    string    Cloud Service ID.
  data.root_cause_type
    string    root cause type
  data.current_cloud_service_id
    string    Owning application ID
  data.issue_contact_person
    string    issue contact person ID
  data.issue_version
    string    Issue version
  data.source
    string    Ticket source
  data.commit_upload_attachment
    string    ticket related attachment
  data.source_id
    string    Issue source id
  data.enterprise_project
    string    Enterprise project ID
  data.virtual_schedule_type
    string    Virtual schedule type
  data.title
    string    Title
  data.regions
    string    Region ID.
  data.description
    string    description
  data.root_cause_comment
    string    root cause analysis
  data.solution
    string    Issue solutions
  data.regions_serch
    string    Regions to be search.
  data.level_approve_config
    string    Ticket level approve config.
  data.suspension_approve_config
    string    Suspension approve config
  data.handle_time
    integer    Handle time.
  data.fount_time
    integer    Fount time
  data.is_common_issue
    boolean    Is common issue.
  data.is_need_change
    boolean    Is need change.
  data.is_enable_suspension
    boolean    Whether to enable suspension
  data.is_start_process_async
    boolean    Whether to asynchronously start process
  data.is_update_null
    boolean    Whether to resubmit empty fields.
  data.creator
    string    creator
  data.operator
    string    operator
  data.is_return_full_info
    boolean    Whether to return all fields.
  data.is_start_process
    boolean    Whether to start the process.
  data.ticket_id
    string    ticket id
  data.real_ticket_id
    string    real ticket id
  data.assignee
    string    assignee
  data.participator
    string    participator
  data.work_flow_status
    string    work flow status
  data.engine_error_msg
    string    engine error msg
  data.baseline_status
    string    baseline_status
  data.ticket_type
    string    ticket_type
  data.phase
    string    phase
  data.sub_tickets.[N].change_ticket_id
    string    change ticket id
  data.sub_tickets.[N].change_ticket_id_sub
    string    change ticket sub id
  data.sub_tickets.[N].whether_to_change
    boolean    whether to change
  data.sub_tickets.[N].is_deleted
    boolean    is deleted
  data.sub_tickets.[N].id
    string    ticket uuid
  data.sub_tickets.[N].main_ticket_id
    string    main ticket id
  data.sub_tickets.[N].parent_ticket_id
    string    parent ticket id
  data.sub_tickets.[N].ticket_id
    string    ticket id
  data.sub_tickets.[N].real_ticket_id
    string    real ticket id
  data.sub_tickets.[N].ticket_path
    string    ticket path
  data.sub_tickets.[N].target_value
    string    target value
  data.sub_tickets.[N].target_type
    string    target type
  data.sub_tickets.[N].create_time
    integer    create time
  data.sub_tickets.[N].update_time
    integer    update time
  data.sub_tickets.[N].creator
    string    creator
  data.sub_tickets.[N].operator
    string    operator
  data.enum_data_list.[N].is_deleted
    boolean    Whether to delete
  data.enum_data_list.[N].match_type
    string    Matching method
  data.enum_data_list.[N].ticket_id
    string    Ticket id
  data.enum_data_list.[N].real_ticket_id
    string    Real ticket id
  data.enum_data_list.[N].name_zh
    string    Chinese name
  data.enum_data_list.[N].name_en
    string    English name
  data.enum_data_list.[N].biz_id
    string    Unique ID.
  data.enum_data_list.[N].prop_id
    string    Field ID
  data.enum_data_list.[N].model_id
    string    Model ID.
  data.id
    string    id
  data.meta_data_version
    integer    meta data version
  data.update_time
    integer    update time
  data.create_time
    integer    create time
  data.is_deleted
    boolean    is deleted
  data.ticket_type_id
    string    ticket type id
  data._form_info
    object    Form info.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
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
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
