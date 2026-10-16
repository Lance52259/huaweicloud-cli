# ListGaussMySqlDedicatedResources

This API is used to obtain the dedicated resource pool list, which includes information about all dedicated resource pools you create.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dedicated-resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

```bash
hcloud GaussDB ListGaussMySqlDedicatedResources --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].id
    string    ID of the dedicated resource pool.
  resources.[N].resource_name
    string    Name of the dedicated resource pool.
  resources.[N].engine_name
    string    DB engine.
  resources.[N].architecture
    string    CPU architecture.
  resources.[N].status
    string    Status of the dedicated resource pool.
  resources.[N].capacity.ram
    integer    Memory size, in GB.
  resources.[N].capacity.volume
    integer    Storage space, in GB.
  resources.[N].capacity.vcpus
    integer    Number of vCPUs.
  resources.[N].availability_zone.[N]
    array<string>    AZ of the dedicated resource pool.
  total_count
    integer    Number of dedicated resource pools.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "architecture": "ARM",
      "availability_zone": [
        "az1xahz"
      ],
      "capacity": {
        "ram": 256,
        "vcpus": 64,
        "volume": 10000000
      },
      "engine_name": "gaussdb-mysql",
      "id": "1d07f7ba-f140-46a7-b002-58ba22ee6ff3",
      "resource_name": "testdcc",
      "status": "NORMAL"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
