# ListFlavors

This API is used to query the enterprise switch specifications available to a tenant.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/flavors`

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
hcloud ESW ListFlavors --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].name
    string    - **Definition**: Enterprise switch flavor name.
    - **Constraints**: N/A
    - **Range**:
       - l2cg.small.ha
       - l2cg.medium.ha
       - l2cg.large.ha
    - **Default value**: N/A
  flavors.[N].id
    string    - **Definition**: Enterprise switch flavor ID.
    - **Constraints**: N/A
    - **Range**: 1 to 3.
    - **Default value**: N/A
  flavors.[N].connections
    integer    - **Definition**: Maximum number of Layer 2 connections that an enterprise switch with this flavor supports.
    - **Constraints**: N/A
    - **Range**: 1, 3, or 6
    - **Default value**: N/A
  flavors.[N].bandwidth
    integer    - **Definition**: Maximum bandwidth that an enterprise switch with this flavor supports.
    - **Constraints**: The unit is Gbit/s.
    - **Range**: 3, 5, or 10
    - **Default value**: N/A
  flavors.[N].pps
    integer    - **Definition**: Maximum number of packets that an enterprise switch with this flavor supports.
    - **Constraints**: N/A
    - **Range**: 500000, 1000000, or 2000000
    - **Default value**: N/A
  flavors.[N].available_zones.[N]
    array<string>    AZ ID.
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "available_zones": [
        "cn-southwest-242b",
        "cn-southwest-242a"
      ],
      "bandwidth": 3,
      "connections": 1,
      "id": "1",
      "name": "l2cg.small.ha",
      "pps": 500000
    },
    {
      "available_zones": [
        "cn-southwest-242b",
        "cn-southwest-242a"
      ],
      "bandwidth": 5,
      "connections": 3,
      "id": "2",
      "name": "l2cg.medium.ha",
      "pps": 1000000
    },
    {
      "available_zones": [
        "cn-southwest-242b",
        "cn-southwest-242a"
      ],
      "bandwidth": 10,
      "connections": 6,
      "id": "3",
      "name": "l2cg.large.ha",
      "pps": 2000000
    }
  ],
  "request_id": "7c7d90893b78412b49b2075a685fdebd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
