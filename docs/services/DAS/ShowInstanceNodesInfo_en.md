# ShowInstanceNodesInfo

Show instance node information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instance/get-instance-nodes-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --all_nodes
    optional    string    query    -
  --engine_type
    optional    string    query    Database engine type
  --instance_id
    optional    string    query    Instance ID
  --show_hidden_nodes
    optional    string    query    -
```

## Examples

1. Run `hcloud DAS ShowInstanceNodesInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowInstanceNodesInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_nodes": "value",
    "engine_type": "value",
    "instance_id": "value",
    "show_hidden_nodes": "value"
  }
}
```

```bash
hcloud DAS ShowInstanceNodesInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID
  instance_name
    string    Instance name
  nodes.[N].id
    string    Node ID
  nodes.[N].name
    string    Node name
  nodes.[N].role
    string    Node role
  nodes.[N].status
    string    Node status
  nodes.[N].type
    string    Node type
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
