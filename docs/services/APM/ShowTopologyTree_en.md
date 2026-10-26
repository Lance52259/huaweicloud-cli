# ShowTopologyTree

This API is used to obtain an application tree.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/cmdb/topology-trees/get-topology-trees`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowTopologyTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowTopologyTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowTopologyTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
