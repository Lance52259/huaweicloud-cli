# DeleteMongosNode

This API is used to delete mongos nodes from a cluster instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/mongos-node`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --node_list.[N]
    required    array<string>    body    nodeId
```

## Examples

1. Run `hcloud DDS DeleteMongosNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS DeleteMongosNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_list": [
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
hcloud DDS DeleteMongosNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. This parameter is returned only for pay-per-use DB instances.
  order_id
    string    Order ID. This parameter is returned only for yearly/monthly DB instances.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
