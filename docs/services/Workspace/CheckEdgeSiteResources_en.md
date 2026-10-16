# CheckEdgeSiteResources

Checks edge site resources.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/check-edge-site-resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    required    string    body    AZ ID.
  --flavor_id
    optional    string    body    Specification ID.
  --resource_counts
    optional    integer    body    Number of required resources.
  --volumes.[N].size
    optional    integer    body    Disk size, in GB.
  --volumes.[N].type
    optional    string    body    Disk type.
```

## Examples

1. Run `hcloud Workspace CheckEdgeSiteResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CheckEdgeSiteResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "availability_zone_id": "value",
    "flavor_id": "value",
    "resource_counts": 1,
    "volumes": [
      {
        "size": 1,
        "type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CheckEdgeSiteResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_enough
    integer    Whether quotas are enough. The value can be **1** (yes) and **0** (no).
  resource_remainder.[N].type
    string    Resource type.
  resource_remainder.[N].remainder
    integer    Number of remaining resources.
  resource_remainder.[N].need
    integer    Number of required resources.
  resource_remainder.[N].volume_type
    string    Disk type. This parameter is returned when **type** is set to **volume_gigabytes**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_enough": 1,
  "resource_remainder": [
    {
      "need": 0,
      "remainder": 0,
      "type": "string",
      "volume_type": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
