# AddClusterToAvailableZone

Add a specified cluster to an AZ.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcserviceaccess/clusters`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --available_zone_id
    required    string    query    Indicates the AZ ID.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --cluster_res_ids.[N]
    required    array<string>    body    Indicates the list ID of cluster that are not associated with AZs.
```

## Examples

1. Run `hcloud ManageOneSCHCS AddClusterToAvailableZone --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS AddClusterToAvailableZone --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "cluster_res_ids": [
      {}
    ]
  },
  "query": {
    "available_zone_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS AddClusterToAvailableZone --cli-profile=profileName --cli-jsonInput=request.json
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
