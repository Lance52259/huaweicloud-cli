# UpdateSchedule

This API is used to update a schedule.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/schedule/{{schedule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateSchedule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateSchedule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "absolute": {
      "end_time": 0,
      "start_time": 0
    },
    "description": "string",
    "name": "string",
    "object_id": "string",
    "periodic": [
      {
        "end_time": "15:24:00",
        "end_week": 0,
        "start_time": "12:24:00",
        "start_week": 0,
        "type": 0,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
