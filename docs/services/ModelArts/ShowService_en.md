# ShowService

This API is used to obtain the details about a model service based on the service ID.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID. You can obtain the service ID from the response body when creating a service or obtain the services owned by the current user by calling the API for querying the service list. The service_id field indicates the service ID.
```

## Examples

```bash
hcloud ModelArts ShowService --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  service_id
    string    Service ID
  service_name
    string    Service name
  description
    string    Service description
  tenant
    string    Tenant to which a service belongs
  project
    string    Project to which a service belongs
  owner
    string    User to which a service belongs
  publish_at
    number    Latest service release time, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
  infer_type
    string    Inference mode. Options:
    - **real-time**
    - **batch**
    - [**edge**](tag:hc,hk)
  workspace_id
    string    Workspace ID
  cluster_id
    string    ID of the dedicated resource pool used by the real-time or batch service. This parameter is available only when a dedicated resource pool is used.
  vpc_id
    string    ID of the VPC to which the real-time service instance belongs. This parameter is available when the network configuration is customized.
  subnet_network_id
    string    ID of the subnet to which the real-time service instance belongs. This parameter is available when the network configuration is customized.
  security_group_id
    string    Security group to which the real-time service instance belongs. This parameter is available when the network configuration is customized.
  status
    string    Service status. The options are as follows:
    - **running**: The service is running properly.
    - **deploying**: The service is being deployed, including image creation and resource scheduling deployment.
    - **concerning**: An alarm has been generated, indicating that some backend instances malfunction.
    - **failed**: Deploying the service failed. For details about the failure cause, see the event and log tab pages.
    - **stopped**: The service has been stopped.
    - **finished**: Service running is completed. This status is available only for batch services.
    - **stopping**: The service is being stopped.
    - **deleting**: The service is being deleted.
    - **pending**: The service is pending. This status is available only for real-time services.
    - **waiting**: The resource is being queued. This status is available only for real-time services.
  progress
    integer    Deployment progress. This parameter is available when the status is **deploying**.
  error_msg
    string    Error message. When **status** is **failed**, an error message carrying the failure cause is returned.
  config.[N].model_version
    string    Model version
  config.[N].finished_time
    number    Task completion time, in milliseconds calculated from 1970.1.1 0:0:0 UTC. This parameter is not returned before the task is complete.
  config.[N].custom_spec.gpu_p4
    number    Number of GPUs, which can be a decimal. The value cannot be smaller than 0, with the third decimal place is rounded off. This parameter is optional and is not used by default.
  config.[N].custom_spec.memory
    integer    Memory in MB, which must be an integer
  config.[N].custom_spec.cpu
    number    Number of CPU cores, which can be a decimal. The value cannot be smaller than 0.01, with the third decimal place is rounded off.
  config.[N].custom_spec.ascend_a310
    integer    Number of Ascend chips. This parameter is optional and is not used by default. Either this parameter or **gpu** is configured.
  config.[N].envs.{*}
    string    Environment variable key-value pair required for running a model
  config.[N].specification
    string    Resource specifications, for example, modelarts.vm.cpu.2u/modelarts.vm.gpu.pnt004/modelarts.vm.ai1.snt3. If this parameter is set to custom, a customized flavor is used, which matches the custom_spec field.
  config.[N].weight
    integer    Traffic weight allocated to a model
  config.[N].source_type
    string    Model source. This parameter is returned when a model is created using ExeML. The value is **auto**.
  config.[N].model_id
    string    Model ID
  config.[N].src_path
    string    OBS path for storing the input data of a batch task, for example, https://xxx.obs.myhwclouds.com/image/.
  config.[N].req_uri
    string    Inference path invoked in a batch task, for example, /.
  config.[N].mapping_type
    string    Mapping type of the input data, which can be **file** or **csv**
  config.[N].start_time
    number    Task start time, in milliseconds calculated from 1970.1.1 0:0:0 UTC. This parameter is not returned before the task starts.
  config.[N].cluster_id
    string    ID of a dedicated resource pool used by a service instance. This parameter is returned only when a dedicated resource pool is configured.
  config.[N].nodes.[N].memory
    integer    Memory size, in MB
  config.[N].nodes.[N].os_version
    string    OS version of a node
  config.[N].nodes.[N].cpu
    integer    Number of CPU cores
  config.[N].nodes.[N].created_at
    string    Creation time, in the format of YYYY-MM-DDThh:mm:ss (UTC)
  config.[N].nodes.[N].description
    string    Node description.
  config.[N].nodes.[N].message
    string    Indicates the reason when instance_status is failed or notReady.
  config.[N].nodes.[N].predict_url
    string    Inference URL of a node
  config.[N].nodes.[N].enable_gpu
    boolean    Whether to enable GPUs
  config.[N].nodes.[N].gpu_num
    integer    Number of GPUs
  config.[N].nodes.[N].host_ips.[N]
    array<string>    Host IP address of a node
  config.[N].nodes.[N].updated_at
    string    Update time, in the format of YYYY-MM-DDThh:mm:ss (UTC)
  config.[N].nodes.[N].node_label
    string    Node label
  config.[N].nodes.[N].os_type
    string    OS type of a node
  config.[N].nodes.[N].name
    string    Name of an edge node
  config.[N].nodes.[N].os_name
    string    OS name of a node
  config.[N].nodes.[N].arch
    string    Node architecture
  config.[N].nodes.[N].id
    string    Edge node ID
  config.[N].nodes.[N].instance_status
    string    Running status of a model instance on the node. The options are as follows:
    - running: The task is running.
    - stopped: The service has been stopped.
    - notReady: not ready.
    - failed: The task fails to be executed.
  config.[N].nodes.[N].state
    string    Host status, which can be **RUNNING**, **FAIL**, or **UNCONNECTED**
  config.[N].nodes.[N].deployment_num
    integer    Number of application instances deployed on a node
  config.[N].nodes.[N].host_name
    string    Host name of a node
  config.[N].mapping_rule
    object    Mapping between input parameters and CSV data. This parameter is mandatory only when **mapping_type** is set to **csv**.
  config.[N].model_name
    string    Model name
  config.[N].src_type
    string    Data source type. This parameter is returned only when **ManifestFile** is used.
  config.[N].dest_path
    string    OBS path to the output data of a batch job Example: https://xxx.obs.myhwclouds.com/res/.
  config.[N].instance_count
    integer    Number of instances deployed for a model
  config.[N].status
    string    Service status. Options: 
    - **running**: The service is running properly. 
    - **deploying**: The service is being deployed, including image creation and resource scheduling deployment. 
    - **concerning**: An alarm has been generated, indicating that some backend instances malfunction. 
    - **failed**: Deploying the service failed. For details about the failure cause, see the event and log tab pages. 
    - **stopped**: The service has been stopped. 
    - **finished**: Service running is completed. This status is available only for batch services.
  config.[N].scaling
    boolean    Whether auto scaling is enabled
  config.[N].support_debug
    boolean    Whether a model supports online debugging
  config.[N].additional_properties.{*}
    string    Additional model deployment attribute
  config.[N].pool_name
    string    Specifies the ID of the new dedicated resource pool. By default, this parameter is left blank, indicating that the dedicated resource pool is not used. This parameter corresponds to the ID of the new resource pool.
  config.[N].affinity.node_affinity.mode
    string    Node affinity mode. The value required indicates strong affinity. A service instance can be scheduled only to a specified node. If the specified node does not exist, the scheduling fails. preferred indicates weak affinity. A service instance tends to be scheduled to a specified node. If the specified node does not meet the scheduling conditions, the service instance will be scheduled to another node.
  config.[N].affinity.node_affinity.pool_infos.[N].pool_name
    string    Cluster name. The cluster name must be in the outer pool_name.
  config.[N].affinity.node_affinity.pool_infos.[N].nodes.[N].name
    string    Node name, which corresponds to the private IP address of the node.
  access_address
    string    Access address of an inference request. This parameter is available when **infer_type** is set to **real-time**.
  bind_access_address
    string    Request address of a custom domain name. This parameter is available after a domain name is bound.
  invocation_times
    number    Total number of service calls
  failed_times
    number    Number of failed service calls
  is_shared
    boolean    Whether a service is subscribed
  shared_count
    number    Number of subscribed services
  schedule.[N].duration
    integer    Value mapping a time unit. For example, if the task stops after two hours, set **time_unit** to **HOURS** and **duration** to **2**.
  schedule.[N].time_unit
    string    Scheduling time unit. Possible values are **DAYS**, **HOURS**, and **MINUTES**.
  schedule.[N].type
    string    Scheduling type. Currently, the value can only be stop, indicating that the task automatically stops after a specified period of time.
  update_time
    number    Time when the configuration used by the current service is updated, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
  debug_url
    string    Online debugging address of a real-time service. This parameter is available only when the model supports online debugging and there is only one instance.
  due_time
    number    Time when an online service automatically stops, in milliseconds calculated from 1970.1.1 0:0:0 UTC. If automatic stop is not configured, this parameter is not returned.
  operation_time
    number    Operation time of a request
  transition_at
    number    Time when the service status changes
  is_free
    boolean    Whether a free-of-charge flavor is used
  additional_properties.{*}
    string    Additional service attribute
  pool_name
    string    Specifies the ID of the new dedicated resource pool. By default, this parameter is left blank, indicating that the dedicated resource pool is not used. This parameter corresponds to the ID of the new resource pool.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_address": "https://xxxxx.apigw.xxxxx.com/v1/infers/088458d9-5755-4110-97d8-1d21065ea10b/f76f20ba-78f5-44e8-893a-37c8c600c02f",
  "additional_properties": {},
  "cluster_id": "088458d9-5755-4110-97d8-1d21065ea10b",
  "config": [
    {
      "additional_properties": {},
      "custom_spec": {},
      "envs": {},
      "instance_count": 1,
      "model_id": "044ebf3d-8bf4-48df-bf40-bad0e664c1e2",
      "model_name": "jar-model",
      "model_version": "1.0.1",
      "scaling": false,
      "specification": "custom",
      "status": "notReady",
      "support_debug": false,
      "weight": 100
    }
  ],
  "failed_times": 0,
  "infer_type": "real-time",
  "invocation_times": 0,
  "is_free": false,
  "is_shared": false,
  "operation_time": 1586249085447,
  "owner": "xxxxx",
  "progress": 100,
  "project": "xxxxx",
  "publish_at": 1585809231902,
  "service_id": "f76f20ba-78f5-44e8-893a-37c8c600c02f",
  "service_name": "service-demo",
  "shared_count": 0,
  "status": "running",
  "tenant": "xxxxx",
  "transition_at": 1585809231902,
  "update_time": 1585809358259,
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
