# ListStorageType

This API is used to query the database disk type in the current region.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/storage-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_name
    optional    string    query    Specifies the database type.
    The value is DDS-Community.
```

## Examples

```bash
hcloud DDS ListStorageType --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  storage_type.[N].name
    string    Indicates the storage type. Its value can be:
    - ULTRAHIGH: indicates the SSD type
  storage_type.[N].az_status.{*}
    string    The key is an AZ code and the value is the status, including the following status:
    - normal: indicates that the specifications are on sale.
    - unsupported: The disk type is not supported.
    - sellout: indicates the specifications are sold out.
  dss_pool_info.[N].az_name
    string    Indicates the name of the AZ where the dss_pool is located.
  dss_pool_info.[N].free_capacity_gb
    string    Indicates the available capacity of DSS.
    Unit: GB
  dss_pool_info.[N].dss_pool_volume_type
    string    Indicates the disk type of DSS storage pool.
  dss_pool_info.[N].dss_pool_id
    string    Indicates the DSS pool ID.
  dss_pool_info.[N].dss_pool_status
    string    Indicates the dss_pool status. Its value can be any of the following:
    - available
    - deploying
    - enlarging
    - frozen
    - sellout
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dss_pool_info": [
    {
      "az_name": "az1xahz",
      "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
      "dss_pool_status": "available",
      "dss_pool_volume_type": "ULTRAHIGH",
      "free_capacity_gb": 150
    }
  ],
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
