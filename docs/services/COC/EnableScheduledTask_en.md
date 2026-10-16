# EnableScheduledTask

Enable scheduled task by id

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/schedule/task/{{task_id}}/enable`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud COC EnableScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC EnableScheduledTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ticket_infos": [
      {
        "scope_id": "value",
        "target_id": "value",
        "ticket_id": "value",
        "ticket_type": "value"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud COC EnableScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
