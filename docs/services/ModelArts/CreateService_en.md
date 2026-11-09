# CreateService

This API is used to deploy a model as a service.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config.[N].instance_count
    required    integer    body    Common parameter. Number of instances deployed in a model. The maximum number of instances is 128. To use more instances, submit a service ticket.
  --config.[N].model_id
    required    string    body    Common parameters Model ID. You can obtain the value by calling the API for querying the AI application list.
  --config.[N].specification
    required    string    body    Common parameter. Resource flavor. You can query the supported service deployment flavors. The current version supports **modelarts.vm.cpu.2u**, **modelarts.vm.gpu.pnt004** (must be requested), **modelarts.vm.ai1.snt3** (must be requested), and **custom** (available only when the service is deployed in a dedicated resource pool). To request a flavor,[ submit a service ticket and](tag:hc,hk) obtain permissions from ModelArts O&M engineers. If this parameter is set to **custom**, the **custom_spec** parameter must be specified.
  --infer_type
    required    string    body    Inference mode. The value is real-time/batch[/edge](tag:hc,hk).
    - real-time indicates a real-time service. A model is deployed as a web service.
    Service, which provides online test UI and monitoring capabilities. The service keeps running.
    - Batch is a batch service. A batch service can perform inference on batch data and automatically stops after data processing is complete.
    - [edge indicates an edge service. A model is deployed as a web on an edge node through Intelligent EdgeFabric (IEF).
    Service. The node](tag:hc,hk) must be created on Intelligent EdgeFabric (IEF) in advance.
  --service_name
    required    string    body    Service name, which consists of 1 to 64 characters.[ Only letters, digits, hyphens (-), and underscores (_) are allowed.](tag:hc,hk)
  --additional_properties.{*}.log_report_channels.[N].configuration.log_group_id
    optional    string    body    LTS log group ID. The value contains 64 characters.
  --additional_properties.{*}.log_report_channels.[N].configuration.log_stream_id
    optional    string    body    LTS log stream ID. The value contains 64 characters.
  --additional_properties.{*}.log_report_channels.[N].type
    optional    string    body    Log pipeline type. Currently, only **LTS** is supported.
  --additional_properties.{*}.smn_notification.{*}.events.[N]
    optional    array<integer>    body    Event ID. The options are as follows:
    - **1**: failed
    - **3**: running
    - **7**: concerning
    - **11**: pending
  --additional_properties.{*}.smn_notification.{*}.topic_urn
    optional    string    body    URN of an SMN topic
  --additional_properties.{*}.websocket_upgrade
    optional    boolean    body    Whether the service interface is upgraded to WebSocket. During service deployment, the default value is **false**. During service configuration update, the default value is the value set last time.
    - **false**: Do not upgrade to WebSocket.
    - **true**: Upgrade to WebSocket. This parameter cannot be modified after WebSocket is enabled. WebSocket cannot be enabled together with **Traffic Limit**.
  --cluster_id
    optional    string    body    Dedicated resource pool ID. By default, this parameter is left blank, indicating that dedicated resource pools are not used. When using a dedicated resource pool to deploy services, ensure that the cluster is running properly. After this parameter is configured, the network configuration of the cluster is used, and the **vpc_id** parameter does not take effect. If both this parameter and **cluster_id** in **real-time config** are configured, **cluster_id** in **real-time config** is preferentially used. If a dedicated resource pool is used, either **cluster_id** or **pool_name** must be specified.
  --config.[N].additional_properties.{*}.log_volume.[N].host_path
    optional    string    body    Log path to be mapped on the host
  --config.[N].additional_properties.{*}.log_volume.[N].mount_path
    optional    string    body    Path to the logs in the container
  --config.[N].additional_properties.{*}.max_surge
    optional    number    body    The value must be greater than 0. If this parameter is not set, the default value 1 is used. If the value is less than 1, it indicates the percentage of instances to be added during the rolling upgrade. If the value is greater than 1, it indicates the maximum number of instances to be added during the rolling upgrade.
  --config.[N].additional_properties.{*}.max_unavailable
    optional    number    body    The value must be greater than 0. If this parameter is not set, the default value 0 is used. If the value is less than 1, it indicates the percentage of instances that can be scaled in during the rolling upgrade. If the value is greater than 1, it indicates the number of instances that can be scaled in during the rolling upgrade.
  --config.[N].additional_properties.{*}.persistent_volumes.[N].mount_path
    optional    string    body    Mount path of a volume in the container. Example: /tmp. The container path must not be a system directory, such as / and /var/run. Otherwise, an exception occurs.  It is a good practice to mount the container to an empty directory. If the directory is not empty, ensure that there are no files affecting container startup in the directory. Otherwise, such files will be replaced, resulting in failures to start the container and create the workload.
  --config.[N].additional_properties.{*}.persistent_volumes.[N].name
    optional    string    body    Volume name.
  --config.[N].additional_properties.{*}.persistent_volumes.[N].source_address
    optional    string    body    Specifies the mounting source path. The value is the SFS Turbo ID when an EFS file is mounted.
  --config.[N].additional_properties.{*}.persistent_volumes.[N].storage_type
    optional    string    body    Mount type: sfs_turbo.
  --config.[N].additional_properties.{*}.termination_grace_period_seconds
    optional    integer    body    Graceful stop period of a container.
  --config.[N].affinity.node_affinity.mode
    optional    string    body    Node affinity mode. The value required indicates strong affinity. A service instance can be scheduled only to a specified node. If the specified node does not exist, the scheduling fails. preferred indicates weak affinity. A service instance tends to be scheduled to a specified node. If the specified node does not meet the scheduling conditions, the service instance will be scheduled to another node.
  --config.[N].affinity.node_affinity.pool_infos.[N].nodes.[N].name
    optional    string    body    Node name, which corresponds to the private IP address of the node.
  --config.[N].affinity.node_affinity.pool_infos.[N].pool_name
    optional    string    body    Cluster name. The cluster name must be in the outer pool_name.
  --config.[N].cluster_id
    optional    string    body    Optional for real-time services. ID of a dedicated resource pool. This parameter is left blank by default, indicating that no dedicated resource pool is used. When using a dedicated resource pool to deploy services, ensure that the resource pool is running properly. After this parameter is configured, the network configuration of the cluster is used, and the **vpc_id** parameter does not take effect.
  --config.[N].custom_spec.ascend_a310
    optional    integer    body    Number of Ascend chips. This parameter is optional and is not used by default. Either this parameter or **gpu** is configured.
  --config.[N].custom_spec.cpu
    optional    number    body    Number of CPU cores, which can be a decimal. The value cannot be smaller than 0.01, with the third decimal place is rounded off.
  --config.[N].custom_spec.gpu_p4
    optional    number    body    Number of GPUs, which can be a decimal. The value cannot be smaller than 0, with the third decimal place is rounded off. This parameter is optional and is not used by default.
  --config.[N].custom_spec.memory
    optional    integer    body    Memory in MB, which must be an integer
  --config.[N].deploy_timeout_in_seconds
    optional    integer    body    Timeout interval for deploying a single model instance
  --config.[N].dest_path
    optional    string    body    Mandatory for batch services. OBS path to the output data of a batch job
  --config.[N].envs.{*}
    optional    string    body    Common parameter. (Optional) Environment variable key-value pair required for running a model. By default, this parameter is left blank.
  --config.[N].mapping_rule
    optional    object    body    Optional for batch services. Mapping between input parameters and CSV data. This parameter is mandatory only when **mapping_type** is set to **csv**. The mapping rule is similar to the definition of the input parameters in the **config.json** file. You only need to configure the index parameters under each parameter of the string, number, integer, or boolean type, and specify the value of this parameter to the values of the index parameters in the CSV file to send an inference request. Use commas (,) to separate multiple pieces of CSV data. The values of the index parameters start from **0**. If the value of the index parameter is **-1**, ignore this parameter. For details, see the sample of creating a batch service.
  --config.[N].mapping_type
    optional    string    body    The batch service type is mandatory. Mapping type of the input data. The value can be file or csv.
    - If file is selected, each inference request corresponds to a file in the input data directory. When this mode is used, req_uri corresponding to the model can have only one input parameter and the parameter type is file.
    - If csv is selected, each inference request corresponds to a row of data in the CSV file. If this mode is used, the file name extension in the input data directory must be .csv, and the mapping_rule parameter must be configured to indicate the CSV index corresponding to each parameter in the inference request body.
  --config.[N].nodes.[N]
    optional    array<string>    body    Mandatory for edge services. Edge node ID array. The node ID is the edge node ID on IEF, which can be obtained after the edge node is created on IEF.
  --config.[N].pool_name
    optional    string    body    Specifies the ID of the new dedicated resource pool. By default, this parameter is left blank, indicating that the dedicated resource pool is not used. This parameter corresponds to the ID of the new resource pool. When using dedicated resource pool to deploy services, ensure that the cluster status is normal. If pool_name in real-time config and pool_name in real-time config are configured at the same time, pool_name in real-time config is preferred.
  --config.[N].req_uri
    optional    string    body    Mandatory for batch services. Inference API called in a batch task, which is the RESTful API exposed in the model image. You must select an API URL from the **config.json** file of the model for inference. If a built-in inference image of ModelArts is used, the API is displayed as **/**.
  --config.[N].src_path
    optional    string    body    Mandatory for batch services. OBS path to the input data of a batch job
  --config.[N].src_type
    optional    string    body    Mandatory for batch services. Data source type, which can be **ManifestFile**. By default, this parameter is left blank, indicating that only files in the **src_path** directory are read. If this parameter is set to **ManifestFile**, **src_path** must be set to a specific manifest path. Multiple data paths can be specified in the manifest file. For details, see the manifest inference specifications.
  --config.[N].weight
    optional    integer    body    This parameter is mandatory for **real-time**. Weight of traffic allocated to a model. This parameter is mandatory only when **infer_type** is set to **real-time**. The sum of all weights must be equal to 100. If multiple model versions are configured with different traffic weights in a real-time service, ModelArts will continuously access the prediction API of the service and forward prediction requests to the model instances of the corresponding versions based on the weights.
  --description
    optional    string    body    Service remarks. By default, this parameter is left blank. The value contains a maximum of 100 characters and cannot contain!. < > + &"'
  --pool_name
    optional    string    body    ID of a new-version dedicated resource pool. This parameter is left blank by default, indicating that no dedicated resource pool is used. When using a dedicated resource pool to deploy services, ensure that the cluster is running properly. If both this parameter and **pool_name** in **real-time config** are configured, **pool_name** in **real-time config** is preferentially used. If a dedicated resource pool is used, either **cluster_id** or **pool_name** must be specified.
  --schedule.[N].duration
    optional    integer    body    Value mapping a time unit. For example, if the task stops after two hours, set **time_unit** to **HOURS** and **duration** to **2**.
  --schedule.[N].time_unit
    optional    string    body    Scheduling time unit. Possible values are **DAYS**, **HOURS**, and **MINUTES**.
  --schedule.[N].type
    optional    string    body    Scheduling type. Currently, the value can only be stop, indicating that the task automatically stops after a specified period of time.
  --security_group_id
    optional    string    body    Security group. By default, this parameter is left blank. This parameter is mandatory if **vpc_id** is configured. A security group is a virtual firewall that provides secure network access control policies for service instances. A security group must contain at least one inbound rule to permit the requests whose protocol is TCP, source address is 0.0.0.0/0, and port number is 8080.
  --subnet_network_id
    optional    string    body    ID of a subnet. By default, this parameter is left blank. This parameter is mandatory if **vpc_id** is configured. Enter the network ID displayed in the subnet details on the VPC management console. A subnet provides dedicated network resources that are isolated from other networks.
  --vpc_id
    optional    string    body    ID of the VPC to which a real-time service instance is deployed. By default, this parameter is left blank. In this case, ModelArts allocates a dedicated VPC to each user, and users are isolated from each other. To access other service components in the VPC of the service instance, set this parameter to the ID of the corresponding VPC. Once a VPC is configured, it cannot be modified. If both **vpc_id** and **cluster_id** are configured, only the dedicated resource pool takes effect.
  --workspace_id
    optional    string    body    ID of the workspace to which the service belongs. [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_properties": {
      "{*}": {
        "log_report_channels": [
          {
            "configuration": {
              "log_group_id": "string",
              "log_stream_id": "string"
            },
            "type": "string"
          }
        ],
        "smn_notification": {
          "{*}": {
            "events": [
              {}
            ],
            "topic_urn": "string"
          }
        },
        "websocket_upgrade": true
      }
    },
    "cluster_id": "8abf68a969c3cb3a0169c4acb24b0000",
    "config": [
      {
        "additional_properties": {
          "{*}": {
            "log_volume": [
              {
                "host_path": "string",
                "mount_path": "string"
              }
            ],
            "max_surge": 0,
            "max_unavailable": 0,
            "persistent_volumes": [
              {
                "mount_path": "string",
                "name": "string",
                "source_address": "string",
                "storage_type": "string"
              }
            ],
            "termination_grace_period_seconds": 0
          }
        },
        "affinity": {
          "node_affinity": {
            "mode": "string",
            "pool_infos": [
              {
                "nodes": [
                  {
                    "name": "string"
                  }
                ],
                "pool_name": "string"
              }
            ]
          }
        },
        "cluster_id": "8abf68a969c3cb3a0169c4acb24b0000",
        "custom_spec": {
          "ascend_a310": 0,
          "cpu": 2,
          "gpu_p4": 0,
          "memory": 8192
        },
        "deploy_timeout_in_seconds": 0,
        "dest_path": "https://xxx.obs.myhwclouds.com/res/",
        "envs": {
          "{*}": "value"
        },
        "instance_count": 1,
        "mapping_rule": "{}",
        "mapping_type": "file",
        "model_id": "eb6a4a8c-5713-4a27-b8ed-c7e694499af5",
        "nodes": [
          {}
        ],
        "pool_name": "string",
        "req_uri": "/",
        "specification": "string",
        "src_path": "https://xxx.obs.myhwclouds.com/image/",
        "src_type": "ManifestFile",
        "weight": 0
      }
    ],
    "description": "deploy service",
    "infer_type": "real-time",
    "pool_name": "string",
    "schedule": [
      {
        "duration": 1,
        "time_unit": "HOURS",
        "type": "stop"
      }
    ],
    "security_group_id": "eb6a4a8c-5713-4a27-b8ed-c7e694499af3",
    "service_name": "service-1234",
    "subnet_network_id": "eb6a4a8c-5713-4a27-b8ed-c7e694499af4",
    "vpc_id": "eb6a4a8c-5713-4a27-b8ed-c7e694499af5",
    "workspace_id": "0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_id
    string    Service ID
  resource_ids.[N]
    array<string>    Resource ID array for the resource IDs generated by the target model
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_ids": [
    "INF-f878991839647358@1598319442708"
  ],
  "service_id": "10eb0091-887f-4839-9929-cbc884f1e20e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
