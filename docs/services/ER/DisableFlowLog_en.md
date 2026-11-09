# DisableFlowLog

disable flow log

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs/{{flow_log_id}}/disable`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --flow_log_id
    required    string    path    flow log ID
```

## Examples

```bash
hcloud ER DisableFlowLog --cli-profile=profileName --project_id=value --er_id=value --flow_log_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  flow_log.id
    string    flow log ID
  flow_log.name
    string    flow log name
  flow_log.description
    string    flow log description
  flow_log.project_id
    string    Flow log task creator project ID
  flow_log.resource_type
    string    The type of resource collected:attachment
  flow_log.resource_id
    string    collected resources ID
  flow_log.log_group_id
    string    log group ID
  flow_log.log_stream_id
    string    log stream ID
  flow_log.log_store_type
    string    log store type
  flow_log.log_aggregation_interval
    integer    log aggregation interval, unit s, value range 60-600
  flow_log.created_at
    string    created time
  flow_log.updated_at
    string    updated time
  flow_log.state
    string    Log resource state:pending|available|modifying|deleting|deleted|failed
  flow_log.enabled
    boolean    log switch:true|false
  request_id
    string    request id
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "flow_log": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "ER flow log",
    "enabled": true,
    "id": "b216bc1d-5963-41a7-89f9-779a5128c5ac",
    "log_aggregation_interval": 600,
    "log_group_id": "0139393c-eeb2-49f0-bbd4-c5faec6b1497",
    "log_store_type": "LTS",
    "log_stream_id": "d22c3b44-2f71-470f-83f3-96a8af6956ad",
    "name": "flow_log_update",
    "project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_id": "6f83b848-8331-4271-ac0c-ef94b7686402",
    "resource_type": "attachment",
    "state": "available",
    "updated_at": "2022-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
