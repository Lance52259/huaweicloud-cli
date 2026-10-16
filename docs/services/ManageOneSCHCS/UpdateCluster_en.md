# UpdateCluster

Update the cluster information in the AZ.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcserviceaccess/clusters/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --id
    required    string    path    Indicates the cluster ID.
  --available_zone_id
    required    string    query    Indicates the AZ ID.
  --cloud_infra_id
    optional    string    body    Indicates the cloud resource pool ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value"
  },
  "path": {
    "id": "value"
  },
  "query": {
    "available_zone_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## Common Error Codes

No built-in error code data for this service.
