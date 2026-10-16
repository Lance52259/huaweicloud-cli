# StartCrsApprovalProcess

Start approval process in the CRS scenario.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/approval/v3.0/processes/start`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --callBackVerifyHostInfo
    required    string    query    Indicates the ip address and port.
  --object_id
    required    string    body    Indicates the ID of the object to be approved.
  --object_type
    required    string    body    Indicates the type of the object to be approved.
  --process_id
    required    string    body    Indicates the ID of the approval process.
  --approval_parameter_mode
    optional    string    body    approval parameter mode.
  --attachment_params
    optional    string    body    Additional parameters.
  --operate_type
    optional    string    body    Indicates the operate type of the approv object.
  --service_access_config_id
    optional    string    body    Indicates the ID of the service access config.
  --service_type
    optional    string    body    Indicates the type of the approv object.
  --user_id
    optional    string    body    Indicates the ID of the applicant.
  --user_name
    optional    string    body    Indicates the name of the applicant.
```

## Examples

1. Run `hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "approval_parameter_mode": "value",
    "attachment_params": "value",
    "object_id": "value",
    "object_type": "value",
    "operate_type": "value",
    "process_id": "value",
    "service_access_config_id": "value",
    "service_type": "value",
    "user_id": "value",
    "user_name": "value"
  },
  "query": {
    "callBackVerifyHostInfo": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
