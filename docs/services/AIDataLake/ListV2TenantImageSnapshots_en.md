# ListV2TenantImageSnapshots

Query all image snapshot list for the current tenant. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/image-snapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Parameter Description**: Page size.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 100。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --status
    optional    string    query    **Parameter Description**: Image snapshot status.
    **Constraints**: N/A.
    **Value Range**: 
      - Creating: In progress.
      - Available: Available.
      - Unavailable: Unavailable.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ListV2TenantImageSnapshots --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
