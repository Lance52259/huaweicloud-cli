# CreateWarRoom

Create a tenant WarRoom.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/warrooms`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id_list.[N]
    required    array<string>    body    Impacted application id list
  --enterprise_project_id
    required    string    body    Enterprise project id
  --incident_number
    required    string    body    Incident number
  --schedule_group.[N].role_id
    required    string    body    Role id
  --schedule_group.[N].scene_id
    required    string    body    Scene id
  --war_room_admin
    required    string    body    WarRoom administrator
  --war_room_name
    required    string    body    WarRoom name
  --application_names.[N]
    optional    array<string>    body    A list of impacted application names
  --description
    optional    string    body    WarRoom description
  --notification_modes.[N]
    optional    array<string>    body    Notification Methods Enumeration
    This enumeration defines the various channels for sending notifications:
     - 1: SMS (Short Message Service)
     - 2: Enterprise WeChat (WeCom)
     - 3: DingTalk
     - 4: Feishu (Lark)
     - 5: Phone Call
  --notification_type
    optional    string    body    Notification type
  --participant.[N]
    optional    array<string>    body    Participator of WarRoom
  --region_code_list.[N]
    optional    array<string>    body    Region id
  --region_names.[N]
    optional    array<string>    body    A list of region names
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateWarRoom --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateWarRoom --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application_id_list": [
      {}
    ],
    "application_names": [
      {}
    ],
    "description": "Problems recover quickly",
    "enterprise_project_id": "string",
    "incident_number": 360243622,
    "notification_modes": [
      {}
    ],
    "notification_type": "string",
    "participant": [
      {}
    ],
    "region_code_list": [
      {}
    ],
    "region_names": [
      {}
    ],
    "schedule_group": [
      {
        "role_id": "string",
        "scene_id": "string"
      }
    ],
    "war_room_admin": "string",
    "war_room_name": "Emergency WarRoom"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateWarRoom --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Description of the response
  data
    string    WarRoom id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
