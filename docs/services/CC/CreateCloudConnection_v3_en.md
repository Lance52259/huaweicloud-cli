# CreateCloudConnection

This API is used to create a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connections`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --cloud_connection.name
    required    string    body    Instance name.
  --cloud_connection.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --cloud_connection.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
```

## Examples

1. Run `hcloud CC CreateCloudConnection/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnection/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_connection": {
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCloudConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "cloud_connection": {
    "admin_state_up": true,
    "bandwidth_package_number": 0,
    "created_at": "2023-09-20T08:28:28Z",
    "description": "cloud-connection description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXX",
    "inter_region_bandwidth_number": 0,
    "name": "cloud-connection name",
    "network_instance_number": 0,
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:28:28Z",
    "used_scene": "vpc"
  },
  "request_id": "d793a71f70e9370278b046ae39338393"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
