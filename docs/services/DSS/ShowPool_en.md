# ShowPool

Obtaining Details of a DSS Storage Pool

- Service: DSS (DSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/pools/{{dss_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dss_id
    required    string    path    The storage pool ID.
  --usage
    optional    boolean    query    Whether capacity information of the storage pool is returned. The value can be **true** (returns capacity information) or **false** (does not return capacity information). The default value is **false**.
```

## Examples

```bash
hcloud DSS ShowPool --cli-profile=profileName --project_id=value --dss_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    The storage pool name.
  id
    string    The storage pool ID.
  project_id
    string    The ID of the belonging project.
  capacity
    integer    The requested storage pool capacity, in GB.
  type
    string    The storage pool type. 
    
    **SAS**: high I/O storage pool 
    **SSD**: ultra-high I/O storage pool
  status
    string    The storage pool status. For details, see [DSS Storage Pool Status](https://support.huaweicloud.com/en-us/api-dss/dss_02_0023.html).
  availability_zone
    string    The AZ where the storage pool resides.
  created_at
    string    The time when the storage pool was created.
  total_capacity_gb
    integer    The total capacity.
  used_capacity_gb
    integer    The used capacity.
  provisioned_capacity_gb
    integer    The allocated capacity.
  max_over_subscription_ratio
    number    The overcommitment ratio.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zone": "AZ1",
  "capacity": 100,
  "created_at": "2022-12-18T15:57:56.299000",
  "id": "c950ee97-587c-4f24-8a74-3367e3da570f",
  "max_over_subscription_ratio": 1,
  "name": "dedicatedStorage01",
  "project_id": "63d910f2705a487ebe4e1c274748d9e1",
  "provisioned_capacity_gb": 700,
  "status": "available",
  "total_capacity_gb": 1000,
  "type": "SSD",
  "used_capacity_gb": 300
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
