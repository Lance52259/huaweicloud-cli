# ListStorageTypes

This API is used to query the disk type of a specified DB engine.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/storage-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --version
    required    string    query    DB version number.
  --ha_mode
    optional    string    query    Instance type. Value:
    **enterprise**: enterprise edition
    **centralization_standard**: primary/standby, which is case insensitive.
```

## Examples

```bash
hcloud GaussDBforopenGauss ListStorageTypes --cli-profile=profileName --project_id=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  storage_type.[N].name
    string    Storage type. Its value can be:
    **ULTRAHIGH**: SSD storage.
    **ESSD**: extreme SSD storage.
  storage_type.[N].az_status.{*}
    string    **key** indicates the AZ ID. **value** indicates the specification status in the AZ and its value can be any of the following:
    **normal**: on sale.
    **unsupported**: not supported.
    **sellout**: sold out.
  storage_type.[N].support_compute_group_type.[N]
    array<string>    Performance specifications. Value:
    **normal**: general-enhanced
    **normal2**: general-enhanced II
    **armFlavors**: Kunpeng general computing-plus
    **armFlavors2Shared**: Kunpeng general computing-plus II (shared)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "storage_type": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "name": "ULTRAHIGH"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
