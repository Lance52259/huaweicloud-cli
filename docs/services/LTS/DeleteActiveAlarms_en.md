# DeleteActiveAlarms

This interface is used to delete active alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{domain_id}}/lts/alarms/sql-alarm/clear`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    domainId
  --events.[N].metadata.event_id
    required    string    body    alarm ID
  --events.[N].metadata.event_name
    required    string    body    alarm name
  --events.[N].metadata.event_severity
    required    string    body    alarm severity
  --events.[N].metadata.event_subtype
    required    string    body    -
  --events.[N].metadata.event_type
    required    string    body    alarm type
  --events.[N].metadata.log_group_name
    required    string    body    Log Group Original Name
  --events.[N].metadata.log_stream_name
    required    string    body    Log Stream Original Name
  --events.[N].metadata.lts_alarm_type
    required    string    body    Alarm rule type (SQL/Keyword)
  --events.[N].metadata.resource_id
    required    string    body    Log Group/Stream Name
  --events.[N].metadata.resource_provider
    required    string    body    alarm source
  --events.[N].metadata.resource_type
    required    string    body    resource type
  --events.[N].starts_at
    required    integer    body    Alarm generation time (time stamp)
```

## Examples

1. Run `hcloud LTS DeleteActiveAlarms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS DeleteActiveAlarms --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "events": [
      {
        "metadata": {
          "event_id": "value",
          "event_name": "value",
          "event_severity": "value",
          "event_subtype": "value",
          "event_type": "value",
          "log_group_name": "value",
          "log_stream_name": "value",
          "lts_alarm_type": "value",
          "resource_id": "value",
          "resource_provider": "value",
          "resource_type": "value"
        },
        "starts_at": 1
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS DeleteActiveAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
