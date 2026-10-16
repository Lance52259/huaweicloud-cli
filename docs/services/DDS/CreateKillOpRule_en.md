# CreateKillOpRule

Create a killOp rule.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/kill-op-rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details.  If you do not have an instance, you can call the API used for creating an instance.
  --node_type
    required    string    body    Node type.
    - mongos_shard: Indicates that the configuration takes effect on both mongos and shard nodes.
    - mongos: Indicates that this parameter takes effect only on mongos nodes in the sharding.
    - shard: Indicates that this parameter takes effect only on shard nodes in the sharding.
    - replica: Indicates that This parameter takes effect only on replica set nodes.
  --operation_types.[N]
    required    array<string>    body    SQL statement operation type. A maximum of six statement types can be selected at the same time. 
    If multiple types are selected, the rule takes effect when any type is matched.
    - insert: Represents insert statement.
    - update: Represents update statement.
    - query: Represents query statement.
    - command: Represents command statement.            
    - remove: Represents deletes statement.
    - getmore: Represents other statement.
  --client_ips.[N]
    optional    array<string>    body    Client connection IP address. Only IPv4 addresses are supported.  The value can be empty, indicating that no restriction is imposed.  A maximum of five IP addresses can be configured.  If multiple IP addresses are configured, the rule takes effect when any IP address is matched.
  --max_concurrency
    optional    integer    body    Maximum number of concurrent requests. Value: The value cannot be a negative number but can be left blank.  The default value is 0, indicating that no restriction is imposed.  The minimum value is 1 and the maximum value is 100000 .  The values of secs_running and max_concurrency cannot be 0 at the same time.
  --namespaces.[N]
    optional    array<string>    body    Indicates the table namespace. Value format: {database name}.{collect name}.
    When multiple groups of information are configured, the rule takes effect when any group of information is matched.
    - Currently, only one group of information can be configured.
    - The value can be empty, indicating that there is no restriction.
    - It's valid for all collect of database when value format {database name}.
    - It's valid for specifies collect of database when value format {database name}.{collect name}.
  --plan_summary
    optional    string    body    Summary plan. It's no restriction when value is empty.
    - COLLSCAN。
    - SORT_KEY_GENERATOR。
    - SKIP。
    - LIMIT。
    - GEO_NEAR_2DSPHERE。
    - GEO_NEAR_2D。
    - AGGREGATE。
    - OR。
  --secs_running
    optional    integer    body    Maximum running duration of a single operation. The value can be empty.  The default value is 0, indicating that no restriction is imposed. Unit: s.  The minimum value is 2 and the maximum value is 86400.  The values of secs_running and max_concurrency cannot be 0 at the same time.
```

## Examples

1. Run `hcloud DDS CreateKillOpRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS CreateKillOpRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "client_ips": [
      {}
    ],
    "max_concurrency": 1,
    "namespaces": [
      {}
    ],
    "node_type": "value",
    "operation_types": [
      {}
    ],
    "plan_summary": "value",
    "secs_running": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS CreateKillOpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
