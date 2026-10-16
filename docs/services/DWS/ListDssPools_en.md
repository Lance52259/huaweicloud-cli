# ListDssPools

Obtain the dedicated distributed storage pool list, including only the SSD dedicated resource pool information enabled by the user.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/dss-pools`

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
hcloud DWS ListDssPools --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  pools.[N].id
    string    **Parameter Description**:
    Dedicated distributed storage pool name.
    **Value Range**:
    N/A.
  pools.[N].name
    string    **Parameter Description**:
    Dedicated distributed storage pool ID.
    **Value Range**:
    N/A.
  pools.[N].type
    string    **Parameter Description**:
    Storage type of the dedicated distributed storage pool.
    **Value Range**:
    - SSD: Ultra-high I/O dedicated distributed storage pool.
  pools.[N].project_id
    string    **Parameter Description**:
    Project ID. For details, see [Obtaining a Project ID](dws_02_0011.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  pools.[N].availability_zone
    string    **Parameter Description**:
    AZ to which the dedicated distributed storage pool belongs.
    **Value Range**:
    N/A.
  pools.[N].capacity
    integer    **Parameter Description**:
    Applied dedicated distributed storage capacity, in TB.
    **Value Range**:
    N/A.
  pools.[N].status
    string    **Parameter Description**:
    Status of the dedicated distributed storage pool.
    **Value Range**:
    - available: The dedicated distributed storage pool is in the available state.
    - deploying: The dedicated distributed storage pool is being deployed and cannot be used.
    - extending: The dedicated distributed storage pool is being expanded and can be used.
  pools.[N].created_at
    string    **Parameter Description**:
    Creation time of the dedicated distributed storage pool.
    **Value Range**:
    Time format: UTC YYYY-MM-DDTHH:MM:SS
  count
    integer    **Parameter Description**:
    Dedicated distributed storage pool count.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "pools": [
    {
      "availability_zone": "AZ1",
      "capacity": 1000,
      "created_at": "2014-12-18T15:57:56.299000",
      "id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "name": "pool-1",
      "project_id": "63d910f2705a487ebe4e1c274748d9e1",
      "status": "available",
      "type": "SSD"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
