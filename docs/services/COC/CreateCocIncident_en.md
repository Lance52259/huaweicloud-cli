# CreateCocIncident

CreateExternalIncident Creating an incident ticket

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/incident/create`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --creator
    required    string    body    creator
  --incident_level
    required    string    body    Event Level
    Reference: enumerated event levels (incident_level)
  --incident_source
    required    string    body    Document Source
    Reference: Enumeration of event sources incident_source
  --incident_title
    required    string    body    event title. The value contains a maximum of 200 characters.
  --incident_type
    required    string    body    Event Category
    Reference: Enumeration of incident types (incident_type)
  --is_service_interrupt
    required    string    body    whether the service is interrupted. The value can be true or false.
  --assignee_role
    optional    string    body    The WFM role, WFM scenario, and owner cannot be empty at the same time.
  --assignee_scene
    optional    string    body    In the WFM scenario, the owner and WFM role cannot be empty at the same time.
  --current_cloud_service.[N]
    optional    array<string>    body    Home application ID. Currently, only one home application ID is supported.
  --enterprise_project.[N]
    optional    array<string>    body    Enterprise project ID. Currently, only one enterprise project ID is supported.
  --incident_assignee.[N]
    optional    array<string>    body    The owner, scheduling scenario, and scheduling role cannot be empty at the same time. Currently, only one owner is supported.
  --incident_description
    optional    string    body    event description. The maximum length is 600 characters.
  --incident_ownership
    optional    string    body    incident ownership
  --region.[N]
    optional    array<string>    body    region code. This parameter is mandatory if the WarRoom is automatically started. Currently, only one region code is supported.
  --start_time
    optional    integer    body    fault occur time
```

## Examples

1. Run `hcloud COC CreateCocIncident --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateCocIncident --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "assignee_role": "value",
    "assignee_scene": "value",
    "creator": "value",
    "current_cloud_service": [
      {}
    ],
    "enterprise_project": [
      {}
    ],
    "incident_assignee": [
      {}
    ],
    "incident_description": "value",
    "incident_level": "value",
    "incident_ownership": "value",
    "incident_source": "value",
    "incident_title": "value",
    "incident_type": "value",
    "is_service_interrupt": "value",
    "region": [
      {}
    ],
    "start_time": 1
  }
}
```

```bash
hcloud COC CreateCocIncident --cli-profile=profileName --cli-jsonInput=request.json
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
  data.incident_num
    string    Event Ticket No.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "incident_num": "IM202401121015200199403234"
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
