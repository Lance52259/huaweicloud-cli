# ShowAutoNodeExpansionPolicy

This API is used to query an automatic scale-out policy.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/node-auto-expansion-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    Language. 
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. 
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowAutoNodeExpansionPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cpu_threshold
    integer    **Definition**
    CPU usage of nodes for which autoscaling is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100
    **Default Value**
    N/A
  mem_threshold
    integer    **Definition**
    Memory usage of nodes for which autoscaling is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100
    **Default Value**
    N/A
  node_limit
    integer    **Definition**
    Maximum number of nodes that can be automatically added.
    **Constraints**
    N/A
    **Range**
    The value is a positive integer greater than or equal to 1. The maximum value cannot exceed the upper limit of nodes that can be added to the current instance.
    **Default Value**
    N/A
  overload_node_threshold
    integer    **Definition**
    Percentage of overloaded nodes. When the memory or CPU usage of a node is greater than or equal to overload_node_threshold%, automatic scale-out is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100
    **Default Value**
    N/A
  step
    integer    **Definition**
    Number of nodes to be added each time.
    **Constraints**
    N/A
    **Range**
    The value is a positive integer greater than or equal to 1. The maximum value cannot exceed the upper limit of nodes that can be added.
    **Default Value**
    N/A
  switch_option
    boolean    **Definition**
    Whether the switch for automatically adding nodes is enabled. 
    **Constraints**
    N/A
    **Range**
    true: enabled
    false: disabled
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpu_threshold": 0,
  "mem_threshold": 0,
  "node_limit": 0,
  "overload_node_threshold": 0,
  "step": 0,
  "switch_option": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
