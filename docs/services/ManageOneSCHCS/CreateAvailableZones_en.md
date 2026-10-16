# CreateAvailableZones

Create an AZ in a resource pool.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcserviceaccess/available-zones`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --cluster_res_ids.[N]
    required    array<string>    body    Indicates the list ID of cluster.
  --global_name
    required    string    body    Indicates the global name of AZ.The value can contain 1 to 32 characters. Only Chinese characters, letters, hyphens (-), underscores (_), left bracket((), right bracket()) and periods (.).
  --name
    required    string    body    Indicates the AZ name. The value can contain 1 to 32 characters. Only Chinese characters, letters, hyphens (-), underscores (_), left bracket((), right bracket()) and periods (.).
  --manager
    optional    boolean    body    Indicates whether the AZ is manage-az.
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateAvailableZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateAvailableZones --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_res_ids": [
      {}
    ],
    "global_name": "value",
    "manager": true,
    "name": "value"
  },
  "query": {
    "cloud_infra_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "123456"
}
```

## Common Error Codes

No built-in error code data for this service.
