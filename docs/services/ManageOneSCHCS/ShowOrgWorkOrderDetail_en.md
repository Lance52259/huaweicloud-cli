# ShowOrgWorkOrderDetail

Query the details of a process instance under the current organization.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/workorder/v3.0/management/workorders/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --id
    required    string    path    Process instance ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowOrgWorkOrderDetail --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "",
  "applicant": "d3c54aef2c0242fbbe53328b11fca1b7",
  "cancel_flag": true,
  "completion_time": null,
  "create_time": 1725953680904,
  "current_handler": "d3c54aef2c0242fbbe53328b11fca1b7",
  "current_handler_name": "user_01",
  "description": "",
  "id": "20240910153459193954",
  "model_id": "f8a7c824-b8c3-446a-9b93-1c32202f2244",
  "model_type_id": "problem_consultation",
  "name": "test_workorder_name",
  "order_variables": [
    {
      "attr": "0",
      "attrs": {
        "max_length": 255,
        "min_length": 1
      },
      "code": "order_code",
      "extend_value": null,
      "field_sequence": 0,
      "id": "962531c8-e6de-4048-b134-59f0c2b02206",
      "is_display": false,
      "is_system": 1,
      "main_id": null,
      "name": "code",
      "name_en": null,
      "remark": "",
      "type_code": "input",
      "type_id": 1,
      "type_name": "Text",
      "uri": "icon-character",
      "value": "20240910153459193954"
    }
  ],
  "organization_id": null,
  "proc_inst_id": "701974b1-3080-411f-9aeb-6096b385af6f",
  "reject_to_application_flag": true,
  "status": "processing",
  "task_briefs": [
    {
      "can_deal": true,
      "handler_id": "d3c54aef2c0242fbbe53328b11fca1b7",
      "handler_name": "bss_admin",
      "task_def_key": "Activity_0e9u4sa",
      "task_id": "503aff2b-a5ed-4f66-99f5-140664dcca73",
      "task_name": "task_name_001"
    }
  ],
  "task_id": "503aff2b-a5ed-4f66-99f5-140664dcca73",
  "task_ids": "503aff2b-a5ed-4f66-99f5-140664dcca73",
  "task_name": "task_name_001",
  "unified_model_id": "problem_consultation"
}
```

## Common Error Codes

No built-in error code data for this service.
