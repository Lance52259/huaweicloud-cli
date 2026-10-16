# ListAvailableNodeTypes

This API is used to query available node specifications.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/node-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --db_use_type
    required    string    query    Migration scenario.
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  --engine_type
    required    string    query    Engine type.
  --job_direction
    required    string    query    Migration direction. The value can be **up** (to the cloud), **down** (out of the cloud), or **non-dbs** (self-built).
  --is_multi_write
    optional    boolean    query    Whether dual-active disaster recovery is used.
  --is_use_sellout_info
    optional    boolean    query    Whether to check if resources are sold out.
```

## Examples

1. Run `hcloud DRS ListAvailableNodeTypes/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListAvailableNodeTypes/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "db_use_type": "value",
    "engine_type": "value",
    "is_multi_write": true,
    "is_use_sellout_info": true,
    "job_direction": "value"
  }
}
```

```bash
hcloud DRS ListAvailableNodeTypes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  node_types.[N].node_type
    string    Specification type.
  node_types.[N].is_sellout
    boolean    Whether resources are sold out.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node_types": [
    {
      "is_sellout": false,
      "node_type": "micro"
    },
    {
      "is_sellout": false,
      "node_type": "small"
    },
    {
      "is_sellout": false,
      "node_type": "medium"
    },
    {
      "is_sellout": false,
      "node_type": "high"
    },
    {
      "is_sellout": false,
      "node_type": "xlarge"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of job_direction is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
