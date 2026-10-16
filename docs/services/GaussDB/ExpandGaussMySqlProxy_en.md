# ExpandGaussMySqlProxy

This API is used to add database proxy nodes.
Database proxy is unavailable for DB instances in a DeC.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/enlarge`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --node_num
    required    integer    body    Number of proxy nodes to be added.
    
    The value is an integer from 1 to 30.
    
    Constraints: The total number of proxy nodes for an instance is no more than 32.
  --proxy_id
    optional    string    body    Proxy instance ID.
    
    If there is only one proxy instance, you do not need to specify this parameter. If there are multiple proxy instances, you must specify the proxy instance that you want to add nodes to.
  --proxy_nodes_az_list.[N]
    optional    array<string>    body    The availability zone setting for the database proxy node.
```

## Examples

1. Run `hcloud GaussDB ExpandGaussMySqlProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ExpandGaussMySqlProxy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_num": 1,
    "proxy_id": "value",
    "proxy_nodes_az_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ExpandGaussMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
