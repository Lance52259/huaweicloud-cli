# ShowTopologyTree

This API is used to obtain an application tree.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/cmdb/topology-trees/get-topology-trees`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    query    Application ID.
  --env_keyword
    optional    string    query    Environment keyword.
  --env_tag_id
    optional    integer    query    Environment tag ID.
  --region_id
    optional    string    query    Region ID.
```

## Examples

1. Run `hcloud APM ShowTopologyTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowTopologyTree --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "business_id": 1,
    "env_keyword": "value",
    "env_tag_id": 1,
    "region_id": "value"
  }
}
```

```bash
hcloud APM ShowTopologyTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topology_tree": {
    "tree": [
      {
        "admin": false,
        "app_id": null,
        "app_name": null,
        "business_id": 162,
        "default": false,
        "display_name": "apm-pu-task",
        "id": "162-55-11",
        "is_admin": false,
        "is_default": false,
        "is_root": false,
        "name": "apm-pu-task",
        "node_type": "APPLICATION",
        "parent": "162-55",
        "real_id": 11,
        "region": null
      },
      {
        "admin": false,
        "app_id": null,
        "app_name": null,
        "business_id": 162,
        "default": false,
        "display_name": "App",
        "id": "162-55",
        "is_admin": false,
        "is_default": false,
        "is_root": false,
        "name": "App",
        "node_type": "SUB_BUSINESS",
        "parent": "162",
        "real_id": 55,
        "region": null
      },
      {
        "admin": false,
        "app_id": null,
        "app_name": null,
        "business_id": 162,
        "default": false,
        "display_name": "LubanApm",
        "id": "162",
        "is_admin": false,
        "is_default": false,
        "is_root": true,
        "name": "LubanApm",
        "node_type": "BUSINESS",
        "parent": null,
        "real_id": 162,
        "region": null
      },
      {
        "admin": false,
        "app_id": 11,
        "app_name": "apm-pu-task",
        "business_id": 162,
        "default": false,
        "display_name": "suzhou-roma-2",
        "id": "162-55-11-11",
        "is_admin": false,
        "is_default": false,
        "is_root": false,
        "name": "suzhou-roma-2",
        "node_type": "ENVIRONMENT",
        "parent": "162-55-11",
        "real_id": 11,
        "region": "suzhou-roma-2"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
