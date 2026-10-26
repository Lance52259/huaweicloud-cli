# ShowKillOpRuleRuleList

Obtains the killOp rule list.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/kill-op-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details.  If you do not have an instance, you can call the API used for creating an instance.
  --limit
    optional    integer    query    Indicates the upper limit of the number of queries.
    - Value range: 1-100.
    - If this parameter is not transferred, the first 100 records are queried by default.
  --namespaces
    optional    string    query    Indicates the table namespace. Value format: {database name}.{collection name}.
    - This parameter is valid for all database and collections when value is empty.
    - This parameter is valid for all collections in a specific database when value format is {database name}.
    - This parameter is valid for a specific collection in a specific database when value format is {database name}.{collection name}.
  --offset
    optional    integer    query    Index position and offset.
    The query starts from the offset of the first data record. The default value is 0. (The offset is 0 data records, indicating that the query starts from the first data record.)
    The value must be a number and cannot be a negative number.
  --operation_types
    optional    string    query    SQL statement operation type.
    - insert: Represents insert statement.
    - update: Represents update statement.
    - query: Represents query statement.
    - command: Represents command statement.            
    - remove: Represents deletes statement.
    - getmore: Represents other statement.
  --plan_summary
    optional    string    query    Summary plan. when value is empty, not constrain.
    - COLLSCAN。
    - SORT_KEY_GENERATOR。
    - SKIP。
    - LIMIT。
    - GEO_NEAR_2DSPHERE。
    - GEO_NEAR_2D。
    - AGGREGATE。
    - OR。
  --status
    optional    string    query    Indicates the status of the killOp rule.
    - ENABLED: The rule is taking effect.
    - DISABLED: The rule is banning。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ShowKillOpRuleRuleList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ShowKillOpRuleRuleList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "namespaces": "value",
    "offset": 1,
    "operation_types": "value",
    "plan_summary": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ShowKillOpRuleRuleList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].id
    string    killOp rule ID.
  rules.[N].operation_types
    string    SQL statement operation type. A maximum of six statement types can be selected at the same time. 
    If multiple types are selected, the rule takes effect when any type is matched.
    - insert: Represents insert statement.
    - update: Represents update statement.
    - query: Represents query statement.
    - command: Represents command statement.            
    - remove: Represents deletes statement.
    - getmore: Represents other statement.
  rules.[N].status
    string    Indicates the status of the killOp rule.
    - ENABLED: The rule is taking effect.
    - DISABLED: The rule is taking banning.
  rules.[N].namespaces
    string    Indicates the table namespace. Value format: {database name}.{collect name}.
    When multiple groups of information are configured, the rule takes effect when any group of information is matched.
    - Currently, only one group of information can be configured.
    - The value can be empty, indicating that there is no restriction.
    - It's valid for all collect of database when value format {database name}.
    - It's valid for specifies collect of database when value format {database name}.{collect name}.
  rules.[N].client_ips
    string    Client connection IP address. Only IPv4 addresses are supported.  The value can be empty, indicating that no restriction is imposed.  A maximum of five IP addresses can be configured.  If multiple IP addresses are configured, the rule takes effect when any IP address is matched.
  rules.[N].plan_summary
    string    Summary plan. It's no restriction when value is empty.
    - COLLSCAN。
    - SORT_KEY_GENERATOR。
    - SKIP。
    - LIMIT。
    - GEO_NEAR_2DSPHERE。
    - GEO_NEAR_2D。
    - AGGREGATE。
    - OR。
  rules.[N].max_concurrency
    integer    Maximum number of concurrent requests. Value: The value cannot be a negative number but can be left blank.  The default value is 0, indicating that no restriction is imposed.  The minimum value is 1 and the maximum value is 100000 .  The values of secs_running and max_concurrency cannot be 0 at the same time.
  rules.[N].secs_running
    integer    Maximum running duration of a single operation. The value can be empty.  The default value is 0, indicating that no restriction is imposed. Unit: s.  The minimum value is 2 and the maximum value is 86400.  The values of secs_running and max_concurrency cannot be 0 at the same time.
  rules.[N].node_type
    string    Node type.
    - mongos_shard: Indicates that the configuration takes effect on both mongos and shard nodes.
    - mongos: Indicates that this parameter takes effect only on mongos nodes in the sharding.
    - shard: Indicates that this parameter takes effect only on shard nodes in the sharding.
    - replica: Indicates that This parameter takes effect only on replica set nodes.
  total_count
    integer    total num.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "client_ips": [
        "172.168.201.144"
      ],
      "id": "f6f2cea4-ce40-4d4c-9d2f-61253d215811",
      "max_concurrency": 0,
      "namespaces": [
        "db.collections"
      ],
      "node_type": "replica",
      "operation_types": [
        "query",
        "insert"
      ],
      "plan_summary": "COLLSCAN",
      "secs_running": 5,
      "status": "ENABLED"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
