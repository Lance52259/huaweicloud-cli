# UpdateSchedule

This API is used to update a schedule.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/schedule/{{schedule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --schedule_id
    required    string    path    **Definition**
    Schedule ID. It can be obtained by calling the API for [querying the schedule list]. The value is obtained from **data.records.schedule_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Schedule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --object_id
    required    string    body    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --absolute.end_time
    optional    integer    body    **Definition**
    Absolute schedule end time.
    **Constraints**
    N/A
    **Range**
    Timestamp (millisecond)
    **Default Value**
    N/A
  --absolute.start_time
    optional    integer    body    **Definition**
    Absolute schedule start time.
    **Constraints**
    N/A
    **Range**
    Timestamp (millisecond)
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Schedule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --periodic.[N].end_time
    optional    string    body    **Definition**
    Periodic schedule end time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --periodic.[N].end_week
    optional    integer    body    **Definition**
    End day of a weekly schedule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --periodic.[N].start_time
    optional    string    body    **Definition**
    Periodic schedule start time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --periodic.[N].start_week
    optional    integer    body    **Definition**
    Start day of a weekly schedule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --periodic.[N].type
    optional    integer    body    **Definition**
    Periodic schedule type.
    **Constraints**
    N/A
    **Range**
    **0**: every day
    **1**: specified days in a week
    **2**: specified period in a week
    **Default Value**
    N/A
  --periodic.[N].week_mask.[N]
    optional    array<integer>    body    **Definition**
    Specific days each week.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CFW UpdateSchedule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateSchedule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "absolute": {
      "end_time": 1,
      "start_time": 1
    },
    "description": "value",
    "name": "value",
    "object_id": "value",
    "periodic": [
      {
        "end_time": "value",
        "end_week": 1,
        "start_time": "value",
        "start_week": 1,
        "type": 1,
        "week_mask": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "schedule_id": "value"
  }
}
```

```bash
hcloud CFW UpdateSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Schedule ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "3ed296c8-96f7-4a6d-a1f8-746d4a8f867a",
    "name": "test"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
