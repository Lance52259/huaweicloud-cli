# UpdateClusterScaling

This API is used to manually add or remove core or task nodes in a cluster that has been created. After an MRS cluster is created, the number of master nodes cannot be adjusted. This API is incompatible with Sahara
Only clusters in the running state can be scaled out or in. For details about the cluster status and ID, see [Querying a Cluster List](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0030.html)."

- Service: MRS (MRS)
- API Version: v1
- Request: `PUT /v1.1/{{project_id}}/cluster_infos/{{cluster_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain a cluster ID, see [Obtaining a Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --parameters.instances
    required    integer    body    Number of nodes to be added or removed.
    
     - The maximum number of nodes to be added is 500 minus the number of core and task nodes. For example, if the current number of core nodes is 3, the number of nodes to be added must be less than or equal to 497.
    
     A maximum of 500 core and task nodes are supported by default. If more than 500 core and task nodes are required, contact technical support engineers or call a background API to modify the database.
    
    
     - Nodes can be deleted for cluster scale-in when the number of core nodes is greater than 3 or the number of task nodes is greater than 0. For example, if there are 5 core nodes and 5 task nodes in a cluster, 2 (5 minus 3) core nodes can be deleted and 5 or fewer task nodes can be deleted.
  --parameters.node_id
    required    string    body    ID of the newly added or removed node. The parameter value is fixed to **node_orderadd**.
  --parameters.scale_type
    required    string    body    - scale_in: cluster scale-in
    - scale_out: cluster scale-out
  --parameters.node_group
    optional    string    body    Node group to be scaled out or in.
    - If the value of **node_group** is **core_node_default_group**, the node group is a core node group.
    - If the value of **node_group** is **task_node_default_group**, the node group is a task node group.
    
     If it is left blank, the default value **core_node_default_group** is used.
  --parameters.order_id
    optional    string    body    Order ID obtained by the system during scale-out or scale-in. You do not need to set the parameter.
  --parameters.scale_without_start
    optional    boolean    body    Whether to start components on the added nodes after cluster scale-out.
    
     - true: Do not start components after scale-out.
     - false: Start components after scale-out.
  --parameters.server_ids.[N]
    optional    array<string>    body    ID list of task nodes to be deleted during task node scale-in.
    
     - This parameter does not take effect when **scale_type** is set to **scale-out**.
     - If **scale_type** is set to **scale-in** and this parameter is not left blank, the system deletes the specified task nodes.
     - If **scale_type** is set to **scale-in** and this parameter is left blank, the system automatically deletes the task nodes based on the system rules.
  --parameters.skip_bootstrap_scripts
    optional    string    body    Whether to skip the bootstrap action. The default value is **false**, indicating that the bootstrap action is performed.
     This parameter is valid only when a bootstrap action is configured during cluster creation and takes effect during scale-out. It indicates whether to perform the bootstrap action specified during cluster creation on added nodes during scale-out.
  --parameters.task_node_info.data_volume_count
    optional    integer    body    Number of data disks on a task node. The value ranges from 0 to 20.
  --parameters.task_node_info.data_volume_size
    optional    integer    body    Data disk storage space of a task node.
    
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  --parameters.task_node_info.data_volume_type
    optional    string    body    Data disk storage type of the task node. Currently, SATA, SAS, and SSD are supported.
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
     - GPSSD: General-purpose SSD
  --parameters.task_node_info.node_size
    optional    string    body    Instance specifications of the task node, for example, c3.4xlarge.2.linux.bigdata. For details about instance specifications, see [ECS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9006.html) and [BMS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9001.html).          You are advised to obtain the specifications supported by the specific version in the corresponding region from the cluster creation page of the MRS console.
  --plan_id
    optional    string    body    Plan ID. This parameter is reserved for extension. You do not need to set this parameter.
  --previous_values.{*}
    optional    string    body    This parameter is reserved for extension. You do not need to set this parameter.
  --service_id
    optional    string    body    Service ID. This parameter is reserved for extension. You do not need to set this parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS UpdateClusterScaling/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateClusterScaling/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "parameters": {
      "instances": 0,
      "node_group": "string",
      "node_id": "string",
      "order_id": "string",
      "scale_type": "scale_in",
      "scale_without_start": true,
      "server_ids": [
        {}
      ],
      "skip_bootstrap_scripts": "string",
      "task_node_info": {
        "data_volume_count": 0,
        "data_volume_size": 0,
        "data_volume_type": "SATA",
        "node_size": "string"
      }
    },
    "plan_id": "string",
    "previous_values": {
      "{*}": "value"
    },
    "service_id": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS UpdateClusterScaling/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result. - succeeded: The operation is successful. - Error codes returned upon operation failures. For details, see [Error Codes](https://support.huaweicloud.com/en-us/api-mrs/ErrorCode.html)."
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
