# ListSchedules

This API is used to query the schedule list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schedules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Maximum number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --object_id
    required    string    query    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    0 - 1024
    **Default Value**
    N/A
  --desc
    optional    string    query    **Definition**
    Schedule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    query    **Definition**
    Schedule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListSchedules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListSchedules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desc": "value",
    "limit": 1,
    "name": "value",
    "object_id": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListSchedules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Quantity limit.
    **Range**
    N/A
  data.offset
    integer    **Definition**
    Offset.
    **Range**
    N/A
  data.records.[N].schedule_id
    string    **Definition**
    Schedule ID.
    **Range**
    N/A
  data.records.[N].name
    string    **Definition**
    Schedule name.
    **Range**
    N/A
  data.records.[N].description
    string    **Definition**
    Schedule description.
    **Range**
    N/A
  data.records.[N].ref_count
    integer    **Definition**
    References.
    **Range**
    N/A
  data.records.[N].periodic.[N].type
    integer    **Definition**
    Periodic schedule type.
    **Range**
    **0**: every day
    **1**: specified days in a week
    **2**: specified period in a week
  data.records.[N].periodic.[N].start_time
    string    **Definition**
    Periodic schedule start time.
    **Range**
    N/A
  data.records.[N].periodic.[N].end_time
    string    **Definition**
    Periodic schedule end time.
    **Range**
    N/A
  data.records.[N].periodic.[N].week_mask.[N]
    array<integer>    **Definition**
    Specific days each week.
    **Range**
    N/A
  data.records.[N].periodic.[N].start_week
    integer    **Definition**
    Start day of a weekly schedule.
    **Range**
    N/A
  data.records.[N].periodic.[N].end_week
    integer    **Definition**
    End day of a weekly schedule.
    **Range**
    N/A
  data.records.[N].absolute.start_time
    string    **Definition**
    Absolute schedule start time.
    **Range**
    N/A
  data.records.[N].absolute.end_time
    string    **Definition**
    Absolute schedule end time.
    **Range**
    N/A
  data.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 2,
    "offset": 0,
    "records": [
      {
        "absolute": {
          "end_time": 1756365845000,
          "start_time": 1752909841782
        },
        "description": "",
        "name": "dfsaasf",
        "periodic": [],
        "ref_count": 0,
        "schedule_id": "4cf990c4-e71c-4540-8852-06693b76f15b"
      },
      {
        "absolute": {},
        "description": "",
        "name": "fdsf",
        "periodic": [
          {
            "end_time": "23:59:59",
            "start_time": "00:00:00",
            "type": 0
          }
        ],
        "ref_count": 0,
        "schedule_id": "8e8bb0b6-bd4b-4970-affe-1fd277d7520f"
      }
    ],
    "total": 2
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
