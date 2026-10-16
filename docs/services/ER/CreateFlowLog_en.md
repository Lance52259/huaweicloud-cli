# CreateFlowLog

Create flow logs for ER instances.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Idempotence identifier
  --er_id
    required    string    path    Enterprise router ID
  --flow_log.log_group_id
    required    string    body    log group ID. Please obtain it from Cloud Log Service. For details, see << Cloud Log Service User Guide>>.
  --flow_log.log_store_type
    required    string    body    log store type:
    - LTS: LTS
  --flow_log.log_stream_id
    required    string    body    log stream id。Please obtain it from Cloud Log Service. For details, see << Cloud Log Service User Guide>>.
  --flow_log.name
    required    string    body    flow log name
  --flow_log.resource_id
    required    string    body    resource id
  --flow_log.resource_type
    required    string    body    Resource type for flow log collection:
      - VPC attachment
      - VGW attachment
      - Peering attachment
  --flow_log.description
    optional    string    body    flow log description
```

## Examples

1. Run `hcloud ER CreateFlowLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER CreateFlowLog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "flow_log": {
      "description": "value",
      "log_group_id": "value",
      "log_store_type": "value",
      "log_stream_id": "value",
      "name": "value",
      "resource_id": "value",
      "resource_type": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ER CreateFlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "flow_log": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "ER flow logs",
    "enabled": true,
    "id": "b216bc1d-5963-41a7-89f9-779a5128c5ac",
    "log_aggregation_interval": 600,
    "log_group_id": "0139393c-eeb2-49f0-bbd4-c5faec6b1497",
    "log_store_type": "LTS",
    "log_stream_id": "d22c3b44-2f71-470f-83f3-96a8af6956ad",
    "name": "flow_log",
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
