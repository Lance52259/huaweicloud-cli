# ListFeatures

Querying Features Supported by CBR
> This API is in the open beta test (OBT) phase and may be unavailable in some regions.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/cbr-features`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be a positive integer.
  --offset
    optional    integer    query    Offset, which is a positive integer.
```

## Examples

```bash
hcloud CBR ListFeatures --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "features.backup_double_az": false,
  "features.bccrack_enable": true,
  "replication.destination_dgw_regions": [
    "cn-southwest-247"
  ],
  "replication.destination_regions": [
    "cn-southwest-248",
    "cn-southwest-252",
    "cn-southwest-247"
  ],
  "replication.enable": true,
  "replication.source_region": "cn-southwest-242"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
