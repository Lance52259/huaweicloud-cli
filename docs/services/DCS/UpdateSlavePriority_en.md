# UpdateSlavePriority

This API is used to configure the replica priority. When the master node is faulty, a replica with a smaller weight has a higher priority to be promoted to master.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/replications/{{node_id}}/slave-priority`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Shard ID.
  --instance_id
    required    string    path    Instance ID.
  --node_id
    required    string    path    Replica ID.
  --slave_priority_weight
    required    integer    body    Replica priority. The value ranges from 0 to 100. Value **0** indicates that the promotion is disabled by default.
```

## Examples

1. Run `hcloud DCS UpdateSlavePriority --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateSlavePriority --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "slave_priority_weight": 1
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateSlavePriority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
