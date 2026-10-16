# BatchBindPoolNodes

This API is used to bind nodes in a logical subpool to another logical subpool when node binding is enabled for a physical dedicated pool.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-bind`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    Resource pool ID. The value is the **metadata.name** field in the resource pool details.
  --nodes.[N].name
    required    string    body    Name of the node to be bound with another pool.
  --drain
    optional    boolean    body    Specifies whether to drain the node to be bound with another pool. **true**: The node will be drained.
  --nodes.[N].quotaName
    optional    string    body    ID of the logical subpool bound to the node. If the value is empty, the node is not bound to any logical subpool.
```

## Examples

1. Run `hcloud ModelArts BatchBindPoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchBindPoolNodes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "drain": true,
    "nodes": [
      {
        "name": "value",
        "quotaName": "value"
      }
    ]
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts BatchBindPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
