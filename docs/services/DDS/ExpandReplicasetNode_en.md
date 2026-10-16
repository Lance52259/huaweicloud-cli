# ExpandReplicasetNode

This API is used to add nodes to a specified replica set instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/replicaset-node`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --num
    required    integer    body    Number of nodes to be added to a replica set instance. If a replica set instance has three nodes, two or four nodes can be added. If a replica set instance has five nodes, only two nodes can be added. If a replica set instance has seven nodes, the standby node cannot be added.
  --is_auto_pay
    optional    boolean    body    This parameter can be specified when expanding the number of nodes in the annual and monthly instances. This parameter does not affect the payment mode of automatic renewal.
      - true: indicates that the order is automatically paid from the account.
      - false: indicates that the order is manually paid from the account. The default value is false.
```

## Examples

```bash
hcloud DDS ExpandReplicasetNode --cli-profile=profileName --project_id=value --instance_id=value --num=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID. This parameter is returned only for pay-per-use DB instances.
  order_id
    string    Order ID. This parameter is returned only when yearly/monthly DB instances are created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
