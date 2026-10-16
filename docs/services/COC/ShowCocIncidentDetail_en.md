# ShowCocIncidentDetail

ShowCocIncidentDetail Obtain event ticket details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/external/incident/{{incident_num}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --incident_num
    required    string    path    Event No
```

## Examples

```bash
hcloud COC ShowCocIncidentDetail --cli-profile=profileName --incident_num=value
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
    string    event ticket number
  data.region.[N]
    array<string>    area code. If the WarRoom is automatically started, this parameter is mandatory. Currently, only one area code is supported.
  data.enterprise_project.[N]
    array<string>    enterprise project ID. Currently, only one enterprise project ID is supported.
  data.current_cloud_service.[N]
    array<string>    home application ID. Currently, only one application ID is supported.
  data.incident_level
    string    Event Level
    Reference: Enumeration of event levels incident_level
  data.is_service_interrupt
    boolean    indicates whether the service is interrupted. The value can be true or false.
  data.start_time
    integer    occur time
  data.fault_recovery_time
    integer    fault recovery time
  data.fault_delineation_time
    integer    fault delineation time
  data.incident_ownership
    string    incident ownership
  data.incident_type
    string    Event Category
    Reference: Enumerate the event type incident_type.
  data.incident_title
    string    event title. The maximum length is 200 characters.
  data.incident_description
    string    event description. The maximum length is 600 characters.
  data.incident_source
    string    Document Source
    Reference: Enumeration of event sources incident_source
  data.incident_assignee.[N]
    array<string>    The owner, scheduling scenario, and scheduling role cannot be empty at the same time. Currently, only one owner is supported.
  data.assignee_scene
    string    In the WFM scenario, the owner and WFM role cannot be empty at the same time.
  data.assignee_role
    string    The WFM role, WFM scenario, and owner cannot be empty at the same time.
  data.warroom_id
    string    warroom_id
  data.handle_time
    integer    timestamp of the last solution submission
  data.status
    string    status key
  data.create_time
    integer    ticket creation timestamp
  data.creator
    string    creator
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
    "assignee_role": "5c98daa7eb014a78a14919089678310b",
    "assignee_scene": "5c98daa7eb014a78a14919089678310b",
    "create_time": 1705025720537,
    "creator": "25819b46251b46218bf6ad238ddd860c",
    "current_cloud_service": [
      "647703203b1e250e0085152a"
    ],
    "enterprise_project": [
      "6d3fb629-fb4f-4f82-ba3a-796cd79c7"
    ],
    "enum_data_list": [
      {
        "enum_key": "6476f89204a797573e827e2d",
        "filed_key": "current_cloud_service_id",
        "name_en": "COC-CIM",
        "name_zh": "COC-CIM"
      }
    ],
    "fault_delineation_time": 1705025720537,
    "fault_recovery_time": 1705025720537,
    "handle_time": 1705025720537,
    "incident_assignee": "25819b46251b46218bf6ad238ddd860c",
    "incident_description": "event description",
    "incident_level": "level_10",
    "incident_num": "IM202401121015200199403234",
    "incident_ownership": "incident_ownership_100",
    "incident_source": "incident_source_manual",
    "incident_title": "event title",
    "incident_type": "inc_type_p_security_issues",
    "is_service_interrupt": true,
    "region": [
      "br-cto-beta"
    ],
    "start_time": 1705025720537,
    "status": "INCIDENT_STATUS_ACKNOWLEDGED",
    "warroom_id": "WR202401131003108420100910"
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
