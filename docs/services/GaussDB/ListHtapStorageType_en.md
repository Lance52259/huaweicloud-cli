# ListHtapStorageType

This API is used to obtain the storage type of an HTAP instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/htap/storage-type/{{database}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --database
    required    string    path    HTAP database name.
    Value:
    - **star-rocks**
    - **click-house**
  --version_name
    required    string    query    Database major version.
```

## Examples

```bash
hcloud GaussDB ListHtapStorageType --cli-profile=profileName --project_id=value --database=value --version_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  storage_type.[N].name
    string    Name of the storage medium.
  storage_type.[N].az_status.{*}
    string    Whether the AZ is supported.
  storage_type.[N].min_volume_size
    integer    Minimum disk size.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "storage_type": [
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "min_volume_size": 50,
      "name": "ULTRAHIGH"
    },
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "unsupported",
        "cn-southwest-244d": "unsupported"
      },
      "min_volume_size": 40,
      "name": "ESSD"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
