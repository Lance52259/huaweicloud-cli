# EnableScheduledTask

Enable scheduled task by id

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/schedule/task/{{task_id}}/enable`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    ID of ScheduledTask
  --ticket_infos.[N].scope_id
    optional    string    body    region id
  --ticket_infos.[N].target_id
    optional    string    body    Application ID associated with Order No.4
  --ticket_infos.[N].ticket_id
    optional    string    body    Order No.4 ID
  --ticket_infos.[N].ticket_type
    optional    string    body    Type of NO.4 Order,Optional,CHANGE/INCIDENT/ALARM/WARROOM
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC EnableScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC EnableScheduledTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ticket_infos": [
      {
        "scope_id": "cn-north-7",
        "target_id": "64db3cb747c26529355eb32f",
        "ticket_id": "CM202405221739540119523656",
        "ticket_type": "CHANGE"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC EnableScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Response Data
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
