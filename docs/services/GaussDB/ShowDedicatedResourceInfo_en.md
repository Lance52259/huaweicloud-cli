# ShowDedicatedResourceInfo

This API is used to query dedicated resources.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dedicated-resource/{{dedicated_resource_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --dedicated_resource_id
    required    string    path    ID of a dedicated resource pool.
```

## Examples

```bash
hcloud GaussDB ShowDedicatedResourceInfo --cli-profile=profileName --project_id=value --dedicated_resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of a dedicated resource pool.
  resource_name
    string    Name of the dedicated resource pool.
  engine_name
    string    Engine name.
  availability_zone_ids.[N]
    array<string>    AZ.
  architecture
    string    Resource specification type.
  status
    string    Status of the dedicated resource pool.
  dedicated_compute_info.vcpus_total
    integer    Total number of vCPUs in the dedicated resource pool.
  dedicated_compute_info.vcpus_used
    integer    Number of used vCPUs in the dedicated resource pool.
  dedicated_compute_info.ram_total
    integer    Total memory size of the dedicated resource pool, in GB.
  dedicated_compute_info.ram_used
    integer    Used memory size of the dedicated resource pool, in GB.
  dedicated_compute_info.spec_code
    string    Compute resource specification code of the dedicated resource pool.
  dedicated_compute_info.host_num
    integer    Number of compute hosts in the dedicated resource pool.
  dedicated_storage_info.spec_code
    string    Storage resource specification code of the dedicated resource pool.
  dedicated_storage_info.host_num
    integer    Number of storage hosts in the dedicated resource pool.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "architecture": "ARM",
  "availability_zone_ids": [
    "az1xahz",
    "az2xahz"
  ],
  "dedicated_compute_info": {
    "host_num": 1,
    "ram_total": 512,
    "ram_used": 256,
    "spec_code": "gaussdb.mysql.c6.host",
    "vcpus_total": 128,
    "vcpus_used": 64
  },
  "dedicated_storage_info": {
    "host_num": 1,
    "spec_code": "gaussdb.mysql.dfvpool.30tb.host"
  },
  "engine_name": "taurus",
  "id": "e097c33-d6b9-4ca5-83cb-6cc79dcf4f06",
  "resource_name": "test_dcc",
  "status": "normal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
