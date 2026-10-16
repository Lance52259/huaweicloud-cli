# SyncOtherResourceAgent

Synchronize offline IDC resource agent information.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/other-resources/uniagent/sync`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_infos.[N].id
    optional    string    body    the ID stored in coc-cmdb for the resource.
  --resource_infos.[N].region_id
    optional    string    body    the region ID to which the resource belongs.
  --resource_infos.[N].resource_id
    optional    string    body    resource id.
  --vendor
    optional    string    body    Cloud service providers.
```

## Examples

1. Run `hcloud COC SyncOtherResourceAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC SyncOtherResourceAgent --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resource_infos": [
      {
        "id": "value",
        "region_id": "value",
        "resource_id": "value"
      }
    ],
    "vendor": "value"
  }
}
```

```bash
hcloud COC SyncOtherResourceAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    task id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "ed0e78ed-91ee-4ef1-ad9f-39daea9cd352"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
