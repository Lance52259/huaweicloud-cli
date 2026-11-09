# ModifyAutoNodeExpansionPolicy

This API is used to configure an automatic scale-out policy.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/node-auto-expansion-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --switch_option
    required    boolean    body    **Definition**
    Whether the switch for automatically adding nodes is enabled. 
    **Constraints**
    N/A
    **Range**
    true: enabled
    false: disabled
    **Default Value**
    N/A
  --cpu_threshold
    optional    integer    body    **Definition**
    CPU usage of nodes for which autoscaling is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100
    **Default Value**
    N/A
  --mem_threshold
    optional    integer    body    **Definition**
    Memory usage of nodes for which autoscaling is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100
    **Default Value**
    N/A
  --node_limit
    optional    integer    body    **Definition**
    Maximum number of nodes that can be automatically added.
    **Constraints**
    N/A
    **Range**
    The value is a positive integer greater than or equal to 1. The maximum value cannot exceed the upper limit of nodes that can be added to the current instance.
    **Default Value**
    The default value is the maximum number of nodes that can be added to the current instance.
  --overload_node_threshold
    optional    integer    body    **Definition**
    Percentage of overloaded nodes. For example, if there are three nodes in the current instance and the policy needs to be triggered when a threshold is reached for two of them, the value can be 67% (= 2/3; rounded up).
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100
    **Default Value**
    N/A
  --step
    optional    integer    body    **Definition**
    Number of nodes to be added each time.
    **Constraints**
    N/A
    **Range**
    The value is a positive integer greater than or equal to 1. The maximum value cannot exceed the upper limit of nodes that can be added.
    **Default Value**
    3
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ModifyAutoNodeExpansionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ModifyAutoNodeExpansionPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cpu_threshold": 0,
    "mem_threshold": 0,
    "node_limit": 0,
    "overload_node_threshold": 0,
    "step": 0,
    "switch_option": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ModifyAutoNodeExpansionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
