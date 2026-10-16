# ShowCocIssuesDetail

ShowCocIssuesDetail Obtain issue ticket details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/external/issues/{{ticket_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ticket_id
    required    string    path    Trouble Ticket No
```

## Examples

```bash
hcloud COC ShowCocIssuesDetail --cli-profile=profileName --ticket_id=value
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
  data.ticket_type
    string    problem type
  data.level
    string    problem level
  data.impacted_cloud_services
    string    The service is affected.
  data.root_cause_cloud_service
    string    responsible service
  data.root_cause_type
    string    root cause type
  data.root_cause_comment
    string    root cause analysis
  data.solution
    string    solution
  data.issue_contact_person
    string    ID of the problem contact person.
  data.reproduce_probability
    string    Recurrence probability
  data.issue_version
    string    version number of the problem
  data.title
    string    question title
  data.virtual_schedule_type
    string    scheduling type
  data.regions
    string    area
  data.description
    string    description
  data.fount_time
    integer    discovery time
  data.is_common_issue
    boolean    common problem
  data.is_need_change
    boolean    indicates whether the change is required.
  data.creator
    string    creator
  data.operator
    string    operator
  data.ticket_id
    string    trouble ticket ID
  data.assignee
    string    owner
  data.work_flow_status
    string    trouble ticket status
  data.phase
    string    phase
  data.update_time
    integer    update time
  data.create_time
    integer    creation time
  data.is_deleted
    boolean    whether to delete
  data.enum_data_list.[N].filed_key
    string    Field KEY identifies which field
  data.enum_data_list.[N].enum_key
    string    enumeration key
  data.enum_data_list.[N].name_zh
    string    Chinese name
  data.enum_data_list.[N].name_en
    string    English name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "assignee": "25819b46251b46218bf6ad238ddd860c",
    "create_time": 1705025720537,
    "creator": "25819b46251b46218bf6ad238ddd860c",
    "description": "test",
    "enum_data_list": [
      {
        "enum_key": "6476f89204a797573e827e2d",
        "filed_key": "current_cloud_service_id",
        "name_en": "COC-CIM",
        "name_zh": "COC-CIM"
      }
    ],
    "fount_time": 1705025720537,
    "impacted_cloud_services": "64f616f2f956aa57c42790af",
    "is_common_issue": true,
    "is_deleted": true,
    "is_need_change": true,
    "issue_contact_person": "25819b46251b46218bf6ad238ddd860c",
    "issue_version": "test",
    "level": "issues_level_2000",
    "operator": "25819b46251b46218bf6ad238ddd860c",
    "phase": "issues_phase_3000",
    "regions": "br-iaas-dgfd6",
    "reproduce_probability": "issues_reproduce_probability_3000",
    "root_cause_cloud_service": "64f616f2f956aa57c42790af",
    "root_cause_comment": "test",
    "root_cause_type": "issues_root_cause_type_5000",
    "solution": "test",
    "ticket_id": "ISU20240528162217012349222",
    "ticket_type": "issues_type_4000",
    "title": "test",
    "update_time": 1705025720537,
    "virtual_schedule_type": "issues_mgmt_virtual_schedule_type_2000",
    "work_flow_status": "issues_work_flow_status_4000"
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
