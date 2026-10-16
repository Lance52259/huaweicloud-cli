# ShowWorkOrderDetail

Query the details of a process instance.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/workorder/v3.0/workorders/{{id}}`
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
hcloud ManageOneSCHCS ShowWorkOrderDetail --cli-profile=profileName --id=value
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
  "applicant": "9322beef0fe44f82845dd1963ac00891",
  "cancel_flag": false,
  "completion_time": null,
  "create_time": 1737964447666,
  "current_handler": [
    "9322beef0fe44f82845dd1963ac00891",
    "1f535507cba849908cb00c2e80d4e05d",
    "f82fb4b7c58a47b7a0dd35eea787faf2"
  ],
  "current_handler_name": [
    "bss_admin",
    "admin1",
    "admin2"
  ],
  "description": "",
  "id": "20250127155545129768",
  "model_id": "problem_consultation:15:10601e3d-0176-4c46-80c6-54cc439e5a80",
  "model_type_id": "problem_consultation",
  "name": "test",
  "order_variables": [
    {
      "attr": 0,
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
      "name": "workOrderId",
      "name_en": null,
      "remark": "",
      "type_code": "input",
      "type_id": 1,
      "type_name": "Text",
      "uri": "icon-character",
      "value": "20250127155545129768"
    },
    {
      "attr": 1,
      "attrs": {
        "max_length": 80,
        "min_length": 1
      },
      "code": "order_title",
      "extend_value": null,
      "field_sequence": 1,
      "id": "8eb4e7da-bafb-4a34-9880-5f41ac4eff49",
      "is_display": true,
      "is_system": 1,
      "main_id": null,
      "name": "title",
      "name_en": null,
      "remark": "",
      "type_code": "input",
      "type_id": 1,
      "type_name": "Text",
      "uri": "icon-character",
      "value": "test"
    }
  ],
  "organization_id": null,
  "proc_inst_id": "33807670-369a-4fbe-9003-e16065d528a2",
  "reject_to_application_flag": true,
  "status": "processing",
  "task_briefs": [
    {
      "can_deal": false,
      "handler_id": "f82fb4b7c58a47b7a0dd35eea787faf2",
      "handler_name": "admin2",
      "task_def_key": "Activity_0e9u4sa",
      "task_id": "b2da10fe-0f5e-4d74-9b50-5a74a4708b76",
      "task_name": "Troubleshooting"
    },
    {
      "can_deal": false,
      "handler_id": "9322beef0fe44f82845dd1963ac00891",
      "handler_name": "bss_admin",
      "task_def_key": "Activity_0e9u4sa",
      "task_id": "9d2f14b1-fcba-4b5a-ba65-52a1088bb032",
      "task_name": "Troubleshooting"
    }
  ],
  "task_id": "a7aa9627-334c-485b-8ee6-1f43617b6af8",
  "task_ids": [
    "b2da10fe-0f5e-4d74-9b50-5a74a4708b76",
    "9d2f14b1-fcba-4b5a-ba65-52a1088bb032",
    "a7aa9627-334c-485b-8ee6-1f43617b6af8"
  ],
  "task_name": "Troubleshooting",
  "unified_model_id": "problem_consultation"
}
```

## Common Error Codes

No built-in error code data for this service.
