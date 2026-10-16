# ListDiskType

Obtain the disk types supported by each AZ.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/disktypes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CSS ListDiskType/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  diskTypes.[N].availabilityZone
    string    **Parameter Explanation**：
    AZ.
    **Range of values**：
    Not involved
  diskTypes.[N].volumeNames.[N]
    array<string>    **Parameter Explanation**：
    Specifies the disk type.
    **Range of values**：
    - SATA: common I/O
    - SAS: high I/O
    - SSD: ultra-high I/O
    - ESSD: ultra-fast SSD
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diskTypes": [
    {
      "availabilityZone": "cn-north-1a",
      "volumeNames": [
        "SATA"
      ]
    },
    {
      "availabilityZone": "cn-north-1b",
      "volumeNames": [
        "SATA",
        "SAS"
      ]
    },
    {
      "availabilityZone": "cn-north-1c",
      "volumeNames": [
        "SATA",
        "SAS",
        "SSD"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
