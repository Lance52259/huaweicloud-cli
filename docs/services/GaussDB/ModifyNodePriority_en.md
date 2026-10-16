# ModifyNodePriority

This API is used to change the failover priority of a read replica.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/priority`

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
    required    string    path    Instance ID.
  --node_id
    required    string    path    Node ID.
  --priority
    required    integer    body    Failover priority.
    
    The value can be **-1** or any number ranging from 1 to 16. If the value is a positive number, a smaller value indicates a higher priority. This priority determines the order in which read replicas are promoted when recovering from a primary node failure. Read replicas with the same priority have the same probability of being promoted to the new primary node. If the value is **-1**, the read replica does not participate in a failover. After the priority of a read replica is set to **-1**, ensure that a single-AZ instance still has at least one read replica or that the remaining nodes of a cross-AZ instance are in different AZs.
```

## Examples

1. Run `hcloud GaussDB ModifyNodePriority --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ModifyNodePriority --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "priority": 1
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyNodePriority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "b054f3e1-64f8-4219-ad48-f9ac494c6983"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
