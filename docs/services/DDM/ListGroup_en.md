# ListGroup

This API is used to obtain the instance group information.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 10.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListGroup --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_list.[N].architecture
    string    CPU architecture
  group_list.[N].cpu_num_per_node
    integer    Number of CPU cores per node
  group_list.[N].endpoint
    string    Connection address of a group. If load balancing is not enabled, the connection address of the node in the group is returned.
  group_list.[N].id
    string    Group ID
  group_list.[N].ipv6_endpoint
    string    IPv6 connection address of a group
  group_list.[N].is_default_group
    boolean    Whether it is a default group
  group_list.[N].is_load_balance
    boolean    Whether load balancing is enabled
  group_list.[N].mem_num_per_node
    integer    Memory size per node, in GB
  group_list.[N].name
    string    Group name
  group_list.[N].node_list.[N].az
    string    AZ where a node resides
  group_list.[N].node_list.[N].id
    string    Node ID
  group_list.[N].node_list.[N].name
    string    Node name
  group_list.[N].role
    string    group role type
  total_count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_list": [
    {
      "architecture": "X86",
      "cpu_num_per_node": 4,
      "endpoint": "x.x.x.x:5066",
      "id": "xxxxxxxxxxxxxxxxxxxxxgr09",
      "ipv6_endpoint": null,
      "is_default_group": false,
      "is_load_balance": true,
      "mem_num_per_node": 8,
      "name": "group-default",
      "node_list": [
        {
          "az": "some_az",
          "id": "yyyyyyyyyyyyyyyyyyyyyyyyyyyyyno09",
          "name": "node_01"
        }
      ],
      "role": "rw"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
