# UpdateNotebook

This API is used to modify the instance configurations, including its name, description, specifications, and image. 
This API applies to the following scenario: When you need to modify the configuration of a notebook instance to adapt to new requirements, you can use this API to update the instance details. Before using this API, ensure that you have logged in to the system and have the permission to perform operations on the target notebook instance. In addition, the notebook instance must have been stopped. After this API is called, the system updates the configuration of the specified notebook instance. If you do not have the permission to perform operations on the specified notebook instance or the notebook instance has not been stopped, the API will return an error message. If the specified notebook instance is not found or the modification to the parameters is invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/notebooks/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --affinity.preferred_during_scheduling_ignored_during_execution.[N].key
    optional    string    body    **Definition**: Affinity description. Both default labels and custom labels are supported. For details about the default node labels, see [Managing Node Labels](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[Managing Node Labels](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk).
    **Constraints**: Labels are key-value pairs. A valid label key consists of two segments: prefix (optional) and name, which are separated by a slash (/).
    **Range**: The name segment is mandatory and must be less than or equal to 63 characters. It must start and end with a letter or digit and only contain letters, digits, hyphens (-), underscores (_), and periods (.). The prefix is optional. If specified, the prefix must be a DNS subdomain: a series of DNS labels separated by periods (.), with a total of no more than 253 characters, followed by a slash (/). For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
    **Default Value**: N/A.
  --affinity.preferred_during_scheduling_ignored_during_execution.[N].operator
    optional    string    body    **Definition**: Operator.
    **Constraints**: N/A
    **Range**: The following operators are supported:
    
    In: The label of the affinity or anti-affinity object is in the label value list (values field).
    NotIn: The label of the affinity or anti-affinity object is not in the label value list (values field).
    Exists: The affinity or anti-affinity object has a specified label key.
    DoesNotExist: The affinity or anti-affinity object does not have a specified label key.
    Gt: The label value of the scheduling node exceeds what is listed (string comparison).
    Lt: The label value of the scheduling node is under what is listed (string comparison).
    **Default Value**: N/A.
  --affinity.preferred_during_scheduling_ignored_during_execution.[N].values.[N]
    optional    array<string>    body    **Definition**: When configuring node affinity, enter the value of the node label.
    Constraints: The value must be 63 characters or fewer (can be empty). If the label value is not empty, the value must start and end with a letter or digit and can contain hyphens (-), underscores (_), periods (.), letters, or digits.
    For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
  --affinity.preferred_during_scheduling_ignored_during_execution.[N].weight
    optional    integer    body    Weight value of the weak affinity node. The value ranges from 0 to 100. The value is **NULL** for strong affinity and optional for weak affinity.
  --affinity.required_during_scheduling_ignored_during_execution.[N].key
    optional    string    body    **Definition**: Affinity description. Both default labels and custom labels are supported. For details about the default node labels, see [Managing Node Labels](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[Managing Node Labels](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk).
    **Constraints**: Labels are key-value pairs. A valid label key consists of two segments: prefix (optional) and name, which are separated by a slash (/).
    **Range**: The name segment is mandatory and must be less than or equal to 63 characters. It must start and end with a letter or digit and only contain letters, digits, hyphens (-), underscores (_), and periods (.). The prefix is optional. If specified, the prefix must be a DNS subdomain: a series of DNS labels separated by periods (.), with a total of no more than 253 characters, followed by a slash (/). For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
    **Default Value**: N/A.
  --affinity.required_during_scheduling_ignored_during_execution.[N].operator
    optional    string    body    **Definition**: Operator.
    **Constraints**: N/A
    **Range**: The following operators are supported:
    
    In: The label of the affinity or anti-affinity object is in the label value list (values field).
    NotIn: The label of the affinity or anti-affinity object is not in the label value list (values field).
    Exists: The affinity or anti-affinity object has a specified label key.
    DoesNotExist: The affinity or anti-affinity object does not have a specified label key.
    Gt: The label value of the scheduling node exceeds what is listed (string comparison).
    Lt: The label value of the scheduling node is under what is listed (string comparison).
    **Default Value**: N/A.
  --affinity.required_during_scheduling_ignored_during_execution.[N].values.[N]
    optional    array<string>    body    **Definition**: When configuring node affinity, enter the value of the node label.
    Constraints: The value must be 63 characters or fewer (can be empty). If the label value is not empty, the value must start and end with a letter or digit and can contain hyphens (-), underscores (_), periods (.), letters, or digits.
    For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
  --affinity.required_during_scheduling_ignored_during_execution.[N].weight
    optional    integer    body    Weight value of the weak affinity node. The value ranges from 0 to 100. The value is **NULL** for strong affinity and optional for weak affinity.
  --custom_spec.arch
    optional    string    body    **Definition**: CPU architecture of an instance.
    **Constraints**: This parameter is mandatory for custom specifications in CPU/GPU dedicated resource pools.
    **Range**: The value can be:
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
    
    **Default Value**: N/A
  --custom_spec.category
    optional    string    body    **Definition**: Specification type of an instance.
    **Constraints**: This parameter is mandatory for custom specifications in CPU/GPU dedicated pools.
    **Range**: The value can be:
    - **CPU**
    - **GPU**
    
    **Default Value**: N/A
  --custom_spec.cpu
    optional    number    body    **Definition**: Number of CPUs of an instance.
    **Constraints**: This parameter is mandatory for custom specifications in CPU/GPU dedicated pools.
    **Range**: The integer part can contain at most 10 digits and the decimal part can contain at most 2 digits. The value cannot be smaller than **0.4**.
    **Default Value**: N/A
  --custom_spec.gpu
    optional    number    body    **Definition**: Number of GPUs of an instance.
    **Constraints**: This parameter is unavailable in CPU dedicated resource pools and is mandatory in GPU dedicated resource pools.
    **Range**: N/A
    **Default Value**: N/A
  --custom_spec.gpu_type
    optional    string    body    **Definition**: GPU acceleration PU of an instance.
    **Constraints**: This parameter is unavailable in CPU dedicated resource pools and is mandatory in GPU dedicated resource pools.
    **Range**: N/A
    **Default Value**: N/A
  --custom_spec.memory
    optional    number    body    **Definition**: Memory size of an instance.
    **Constraints**: This parameter is mandatory for custom specifications in CPU/GPU dedicated pools.
    **Range**: The value must be an integer containing at most 10 digits, and the value cannot be smaller than **513**.
    **Default Value**: N/A
  --custom_spec.resource_flavor
    optional    string    body    **Definition**: Specifications of the target resource pool node selected for the instance.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --data_volumes.[N].capacity
    optional    integer    body    **Definition**: EVS storage capacity, in GB.
    **Constraints**: This parameter is valid only when **category** is **EVS**.
    **Range**: N/A
    **Default Value**: **5**
  --data_volumes.[N].category
    optional    string    body    **Definition**: Extended storage type, for example, **EFS**, **OBS**, or **OBSFS**.
    **Constraints**: N/A
  --data_volumes.[N].dew_secret_name
    optional    string    body    **Definition**: Name of the AK/SK secret stored in DEW.
    **Constraints**: This parameter is mandatory when **category** is set to **OBS**. The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --data_volumes.[N].id
    optional    string    body    **Definition**: ID of the EFS dedicated storage disk.
    **Constraints**: This parameter is mandatory only when **category** is set to **EFS** and **ownership** is set to **DEDICATED**. The value must be in the UUID format, for example, **280a8bd5-03e2-4a5c-bea1-83d81e75bc53**.
  --data_volumes.[N].mount_path
    optional    string    body    **Definition**: Path mounted to the notebook instance.
    **Constraints**: The value can contain at most 256 characters.
  --data_volumes.[N].ownership
    optional    string    body    **Definition**: Resource ownership. **MANAGED** and **DEDICATED** are supported.
    **Constraints**: N/A
  --data_volumes.[N].read_only
    optional    boolean    body    **Definition**: Whether the mounting directory of extended storage is read-only. The default value is **false**, indicating that the directory can be read and written.
    **Constraints**: N/A
  --data_volumes.[N].uri
    optional    string    body    **Definition**: URI of the EFS dedicated storage disk or path of the OBS parallel file system.
    **Constraints**: This parameter is mandatory only when **category** is set to **EFS**, **OBS**, or **OBSFS** and **ownership** is set to **DEDICATED**. The value can contain at most 1,024 characters.
  --description
    optional    string    body    **Definition**: Instance description can be updated.
    **Constraints**: N/A
    **Range**: The value can contain at most 512 characters. Special characters (<>) are not allowed. This parameter is left empty by default.
    **Default Value**: N/A
  --dew_secret_name
    optional    string    body    **Definition**: Name of the AK/SK secret stored in DEW.
    **Constraints**: This parameter is mandatory when **category** is set to **OBS**. The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --endpoints.[N].key_pair_names.[N]
    optional    array<string>    body    **Definition**: Name of the SSH key pair, which can be created and viewed on the **Key Pair** page of the Elastic Cloud Server (ECS) console.
    **Constraints**: N/A
  --endpoints.[N].service
    optional    string    body    **Definition**: Supported services.
    **Constraints**: N/A
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
    
    **Default Value**: N/A
  --flavor
    optional    string    body    **Definition**: The machine specifications of the notebook instance can be changed. Specifications that can be changed. You can call the API in [Querying Flavors Available for a Notebook Instance](ShowSwitchableFlavors.xml) to obtain them.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --hooks.container_hooks.post_start.mode
    optional    string    body    **Definition**: Execution mode of custom scripts, which can be synchronous or asynchronous.
    **Constraints**: N/A
    **Range**: The value can be:
    - **BLOCK**: synchronous
    - **ASYNC**: asynchronous
    
    **Default Value**: **ASYNC**
  --hooks.container_hooks.post_start.script
    optional    string    body    **Definition**: Custom script (Base64 encoding) or absolute path of a script.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --hooks.container_hooks.post_start.type
    optional    string    body    **Definition**: Script type.
    **Constraints**: N/A
    **Range**:
    - **COMMAND**: The script content (Base64-encoded) must be specified.
    - **SCRIPT**: The script path must be specified.
    
    **Default Value**: SCRIPT
  --hooks.container_hooks.pre_start.mode
    optional    string    body    **Definition**: Execution mode of custom scripts, which can be synchronous or asynchronous.
    **Constraints**: N/A
    **Range**: The value can be:
    - **BLOCK**: synchronous
    - **ASYNC**: asynchronous
    
    **Default Value**: **ASYNC**
  --hooks.container_hooks.pre_start.script
    optional    string    body    **Definition**: Custom script (Base64 encoding) or absolute path of a script.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --hooks.container_hooks.pre_start.type
    optional    string    body    **Definition**: Script type.
    **Constraints**: N/A
    **Range**:
    - **COMMAND**: The script content (Base64-encoded) must be specified.
    - **SCRIPT**: The script path must be specified.
    
    **Default Value**: SCRIPT
  --image_id
    optional    string    body    **Definition**: Image ID can be updated. For details, see [Querying Supported Images](ListImage.xml).
    **Constraints**: N/A
    **Range**: Valid image IDs obtained by calling APIs in [Querying Supported Images](ListImage.xml).
    **Default Value**: N/A
  --name
    optional    string    body    **Definition**: Instance name can be updated.
    **Constraints**: N/A
    **Range**: The value can contain at most 128 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. The name can be duplicate.
    **Default Value**: N/A
  --public_network_config.public_network_type
    optional    string    body    **Definition**: Notebook network type.
    **Constraints**:
    - **SHARED**: public network
    - **EXCLUSIVE**: dedicated network
    - **FORBIDDEN**: disabled network
  --storage_new_size
    optional    integer    body    **Definition**: EVS instance capacity that can be expanded dynamically, in GB. Only scale-out is supported.
    **Constraints**: N/A
    **Range**: The capacity can be expanded to at most 4,096 GB.
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateNotebook --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateNotebook --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "affinity": {
      "preferred_during_scheduling_ignored_during_execution": [
        {
          "key": "string",
          "operator": "string",
          "values": [
            {}
          ],
          "weight": 0
        }
      ],
      "required_during_scheduling_ignored_during_execution": [
        {
          "key": "string",
          "operator": "string",
          "values": [
            {}
          ],
          "weight": 0
        }
      ]
    },
    "custom_spec": {
      "arch": "string",
      "category": "string",
      "cpu": 0,
      "gpu": 0,
      "gpu_type": "string",
      "memory": 0,
      "resource_flavor": "string"
    },
    "data_volumes": [
      {
        "capacity": 0,
        "category": "OBS",
        "dew_secret_name": "string",
        "id": "string",
        "mount_path": "string",
        "ownership": "MANAGED",
        "read_only": true,
        "uri": "string"
      }
    ],
    "description": "string",
    "dew_secret_name": "string",
    "endpoints": [
      {
        "key_pair_names": [
          {}
        ],
        "service": "string"
      }
    ],
    "flavor": "string",
    "hooks": {
      "container_hooks": {
        "post_start": {
          "mode": "string",
          "script": "string",
          "type": "string"
        },
        "pre_start": {
          "mode": "string",
          "script": "string",
          "type": "string"
        }
      }
    },
    "image_id": "string",
    "name": "string",
    "public_network_config": {
      "public_network_type": "string"
    },
    "storage_new_size": 0
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateNotebook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  action_progress.[N].status
    string    **Definition**: Job status in a specified step.
    **Range**:
    - **WAITING**: The job is awaiting.
    - **PROCESSING**: The job is being processed.
    - **FAILED**: The job failed.
    - **COMPLETED**: The job is complete.
  action_progress.[N].step
    integer    **Definition**: Job step.
    **Range**:
    - **1**: Prepare storage.
    - **2**: Prepare compute resources.
    - **3**: Configure the network.
    - **4**: Initialize the instance.
  action_progress.[N].description
    string    **Definition**: Job description in a specified step.
    **Range**: N/A
  description
    string    **Definition**: Instance description.
    **Range**: N/A
  endpoints.[N].dev_service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  endpoints.[N].service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  endpoints.[N].uri
    string    **Definition**: Private IP address of the instance.
    **Range**: N/A
  endpoints.[N].key_pair_names.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
  endpoints.[N].extensions.{*}
    string    **Definition**: App-specific URL for accessing the remote development mode of the app. It includes extended configurations of the application. **key** indicates the name of the extended configuration, and **value** indicates the value of the extended configuration.
  fail_reason
    string    **Definition**: Instance failure cause.
    **Range**: N/A
  flavor
    string    **Definition**: Instance flavor.
    1. If you select a system specification, the returned value is the system specification code.
    2. If you select a custom specification when creating an instance, this parameter is always returned as **custom.flavor.spec.code**.
    **Range**: N/A.
  custom_spec.gpu
    number    **Definition**: Number of GPUs of an instance.
    **Range**: N/A
  custom_spec.gpu_type
    string    **Definition**: GPU acceleration PU of an instance.
    **Range**: N/A
  custom_spec.cpu
    number    **Definition**: Number of CPUs of an instance.
    **Range**: The integer part can contain at most 10 digits and the decimal part can contain at most 2 digits. The value cannot be smaller than **0.4**.
  custom_spec.memory
    number    **Definition**: Memory size of an instance.
    **Range**: The value must be an integer containing at most 10 digits, and the value cannot be smaller than **513**.
  custom_spec.arch
    string    **Definition**: CPU architecture of an instance.
    **Range**: The value can be:
    
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
  custom_spec.category
    string    **Definition**: Specification type of an instance.
    **Range**: The value can be:
    
    - **CPU**
    - **GPU**
  custom_spec.resource_flavor
    string    **Definition**: Specifications of the target resource pool node selected for the instance.
    **Range**: N/A
  id
    string    **Definition**: Instance ID.
    **Range**: N/A
  image.arch
    string    **Definition**: Processor architecture supported by the image.
    **Range**
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
  image.create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  image.description
    string    **Definition**: Image description.
    **Range**: Up to 512 characters
  image.dev_services.[N]
    array<string>    **Definition**: Services supported by the image.
    **Range**:
    - **NOTEBOOK**: You can access a notebook instance using HTTPS.
    - **SSH**: You can remotely access a notebook instance from a local IDE through SSH.
  image.id
    string    **Definition**: ID of the image used for creating notebook instances. The ID is in Universally Unique Identifier (UUID) format. For details, see [Querying Supported Images](ListImage.xml).
    **Range**: N/A
  image.name
    string    **Definition**: Image name.
    **Range**: The name can contain a maximum of 512 characters. Lowercase letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  image.namespace
    string    **Definition**: Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
    **Range**: N/A
  image.origin
    string    **Definition**: Image source.
    **Range**:
    - **CUSTOMIZE**: custom image
    - **IMAGE_SAVE**: image saved by a notebook instance
  image.resource_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  image.service_type
    string    **Definition**: Supported image types.
    **Range**:
    - **COMMON**: common image
    - **INFERENCE**: image used for inference
    - **TRAIN**: image used for training
    - **DEV**: image used for development and debugging
    - **UNKNOWN**: image whose supported services are not specified
  image.size
    integer    **Definition**: Image size, in KB.
    **Range**: N/A
  image.status
    string    **Definition**: Image status.
    **Range**:
    - **INIT**: The image is being initialized.
    - **CREATING**: The image is being saved. In this case, the notebook instance is unavailable.
    - **CREATE_FAILED**: Saving the image failed.
    - **ERROR**: An error occurs.
    - **DELETED**: The image has been deleted.
    - **ACTIVE**: The image has been saved, which you can view on the SWR console and use to create notebook instances.
  image.status_message
    string    **Definition**: Build information during image saving.
    **Range**: N/A
  image.support_res_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  image.swr_path
    string    **Definition**: SWR image path.
    **Range**: N/A
  image.tag
    string    **Definition**: Image tag.
    **Range**: N/A
  image.type
    string    **Definition**: Image type.
    **Range**:
    - **BUILD_IN**: built-in system image
    - **DEDICATED**: image you have saved
  image.update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  image.visibility
    string    **Definition**: Image visibility.
    **Range**:
    - **PRIVATE**: private image
    - **PUBLIC**: All users can perform read-only operations based on **image_id**.
  image.workspace_id
    string    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  image.flavor_type
    string    **Definition**: Resource type of the image.
    **Range**:
    - **ASCEND_SNT9**: 910 chip
    - **ASCEND_SNT9B**: 910B chip
    - **ASCEND_SNT3**: 310 chip
  image.swr_instance_id
    string    **Definition**: Enterprise edition SWR repository ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  image.show_name
    string    **Definition**: Image display name. This parameter is available only for preset images.
  image.show_tag
    string    **Definition**: Image display version. This parameter is available only for preset images.
  image.tags.[N].key
    string    **Definition**: TMS tag key.
    **Range**: N/A
  image.tags.[N].value
    string    **Definition**: TMS tag value.
    **Range**: N/A
  lease.create_at
    integer    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  lease.duration
    integer    **Definition**: Instance runtime, which is calculated based on the instance creation time. If the instance creation time plus the runtime is greater than the current time, the system automatically stops the instance.
    **Range**: N/A
  lease.enable
    boolean    **Definition**: Specifies whether to enable auto stop.
    **Range**: Boolean
    - **true**: Auto stop is enabled.
    - **false**: Auto stop is disabled.
  lease.type
    string    **Definition**: Auto stop type.
    **Range**:
    - **TIMING**: auto stop
    - **IDLE**: stop when idle
  lease.update_at
    integer    **Definition**: Time (UTC) when the instance is last updated (excluding liveness check), accurate to millisecond.
    **Range**: N/A
  name
    string    **Definition**: Instance name.
    **Range**: N/A
  pool.id
    string    **Definition**: Dedicated resource pool ID.
    **Range**: N/A
  pool.name
    string    **Definition**: Dedicated resource pool name.
    **Range**: N/A
  status
    string    **Definition**: Instance status.
    **Range**:
    - **INIT**: The instance is being initialized.
    - **CREATING**: The instance is being created.
    - **STARTING**: The instance is being started.
    - **STOPPING**: The instance is being stopped.
    - **DELETING**: The instance is being deleted.
    - **RUNNING**: The instance is running.
    - **STOPPED**: The instance has been stopped.
    - **SNAPSHOTTING**: The image of the instance is being saved.
    - **CREATE_FAILED**: Creating the instance failed.
    - **START_FAILED**: Starting the instance failed.
    - **DELETE_FAILED**: Deleting the instance failed.
    - **ERROR**: An error occurred.
    - **DELETED**: The instance has been deleted.
    - **FROZEN**: The instance is frozen.
  token
    string    **Description**: Token used for notebook authentication.
    **Range**: N/A
  url
    string    **Definition**: URL for accessing the instance.
    **Range**: N/A
  volume.capacity
    integer    **Definition**: Storage capacity.
    **Range**: The default value is 5 GB for EVS and 50 GB for EFS. The maximum value is 4,096 GB.
  volume.category
    string    **Definition**: Supported storage type. For details about the differences between the storage types, see [Selecting Storage in DevEnviron](https://support.huaweicloud.com/intl/en-us/usermanual-standard-modelarts/devtool-modelarts_0004.html#section5)](tag:hk)["Selecting Storage in DevEnviron" in *User Guide*](tag:fcs,fcs-super).
    **Range**:
    - **SFS**
    - **EVS**
    - **OBS**
    - **OBSFS**: parallel file system
    - **EFS**: SFS Turbo
  volume.mount_path
    string    **Definition**: Directory of the notebook instance to which the storage is mounted. Currently, the directory is **/home/ma-user/work/**.
    **Range**: N/A
  volume.ownership
    string    **Definition**: Resource owner.
    **Range**:
    - **MANAGED**: Resources are managed by the service.
    - **DEDICATED**: Resources are managed by the user account. This mode is supported only when the instance category is **EFS**.
  volume.status
    string    **Definition**: EVS disk capacity expansion status, which is **RESIZING** during capacity expansion and does not affect the instance.
    **Range**: N/A
  volume.id
    string    **Definition**: EFS disk ID or OBS storage ID. This parameter is returned only when extended storage is used.
    **Range**: N/A
  volume.read_only
    boolean    **Definition**: Whether the mounting directory of extended storage is read-only.
    **Range**: N/A
  volume.dew_secret_name
    string    **Definition**: Name of the AK/SK secret stored in DEW.
    **Range**: N/A
  volume.evs_sku_code
    string    **Definition**: SKU code of EVS storage.
    **Range**: N/A
  volume.uri
    string    **Definition**: Source path for mounting the storage when **category** is **EFS**, **OBS**, or **OBSFS**.
    **Range**: N/A
  volume.mount_type
    string    **Definition**: Storage mount type.
    **Range**: The value can be:
    
    - **STATIC**: Storage cannot be mounted or unmounted when the instance is running.
    - **DYNAMIC**: Storage can be mounted and unmounted when the instance is running.
  workspace_id
    string    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  feature
    string    **Definition**: Instance type.
    **Range**:
    - **DEFAULT**: free CodeLab instance. Each user can create only one.
    - **NOTEBOOK**: billed instance.
  billing_items.[N]
    array<string>    **Definition**: Billing resource type. **Range**:
    - **STORAGE**: Storage resource billing
    - **COMPUTE**: Computing resources billing
    - **ALL**: All billing types
  user.id
    string    **Definition**: User ID.
    **Range**: N/A
  user.name
    string    **Definition**: Username.
    **Range**: N/A
  user.domain.id
    string    **Definition**: Account ID.
    **Range**: N/A
  user.domain.name
    string    **Definition**: Account name.
    **Range**: N/A
  affinity.required_during_scheduling_ignored_during_execution.[N].key
    string    **Definition**: Affinity description. Both default labels and custom labels are supported. For details about the default node labels, see [Managing Node Labels](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[Managing Node Labels](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk).
    **Constraints**: Labels are key-value pairs. A valid label key consists of two segments: prefix (optional) and name, which are separated by a slash (/).
    **Range**: The name segment is mandatory and must be less than or equal to 63 characters. It must start and end with a letter or digit and only contain letters, digits, hyphens (-), underscores (_), and periods (.). The prefix is optional. If specified, the prefix must be a DNS subdomain: a series of DNS labels separated by periods (.), with a total of no more than 253 characters, followed by a slash (/). For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
    **Default Value**: N/A.
  affinity.required_during_scheduling_ignored_during_execution.[N].operator
    string    **Definition**: Operator.
    **Constraints**: N/A
    **Range**: The following operators are supported:
    
    In: The label of the affinity or anti-affinity object is in the label value list (values field).
    NotIn: The label of the affinity or anti-affinity object is not in the label value list (values field).
    Exists: The affinity or anti-affinity object has a specified label key.
    DoesNotExist: The affinity or anti-affinity object does not have a specified label key.
    Gt: The label value of the scheduling node exceeds what is listed (string comparison).
    Lt: The label value of the scheduling node is under what is listed (string comparison).
    **Default Value**: N/A.
  affinity.required_during_scheduling_ignored_during_execution.[N].values.[N]
    array<string>    **Definition**: When configuring node affinity, enter the value of the node label.
    Constraints: The value must be 63 characters or fewer (can be empty). If the label value is not empty, the value must start and end with a letter or digit and can contain hyphens (-), underscores (_), periods (.), letters, or digits.
    For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
  affinity.required_during_scheduling_ignored_during_execution.[N].weight
    integer    Weight value of the weak affinity node. The value ranges from 0 to 100. The value is **NULL** for strong affinity and optional for weak affinity.
  affinity.preferred_during_scheduling_ignored_during_execution.[N].key
    string    **Definition**: Affinity description. Both default labels and custom labels are supported. For details about the default node labels, see [Managing Node Labels](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[Managing Node Labels](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk).
    **Constraints**: Labels are key-value pairs. A valid label key consists of two segments: prefix (optional) and name, which are separated by a slash (/).
    **Range**: The name segment is mandatory and must be less than or equal to 63 characters. It must start and end with a letter or digit and only contain letters, digits, hyphens (-), underscores (_), and periods (.). The prefix is optional. If specified, the prefix must be a DNS subdomain: a series of DNS labels separated by periods (.), with a total of no more than 253 characters, followed by a slash (/). For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
    **Default Value**: N/A.
  affinity.preferred_during_scheduling_ignored_during_execution.[N].operator
    string    **Definition**: Operator.
    **Constraints**: N/A
    **Range**: The following operators are supported:
    
    In: The label of the affinity or anti-affinity object is in the label value list (values field).
    NotIn: The label of the affinity or anti-affinity object is not in the label value list (values field).
    Exists: The affinity or anti-affinity object has a specified label key.
    DoesNotExist: The affinity or anti-affinity object does not have a specified label key.
    Gt: The label value of the scheduling node exceeds what is listed (string comparison).
    Lt: The label value of the scheduling node is under what is listed (string comparison).
    **Default Value**: N/A.
  affinity.preferred_during_scheduling_ignored_during_execution.[N].values.[N]
    array<string>    **Definition**: When configuring node affinity, enter the value of the node label.
    Constraints: The value must be 63 characters or fewer (can be empty). If the label value is not empty, the value must start and end with a letter or digit and can contain hyphens (-), underscores (_), periods (.), letters, or digits.
    For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
  affinity.preferred_during_scheduling_ignored_during_execution.[N].weight
    integer    Weight value of the weak affinity node. The value ranges from 0 to 100. The value is **NULL** for strong affinity and optional for weak affinity.
  run_user.uid
    integer    User ID of the container startup user.
  run_user.gid
    integer    Group ID of the container startup user.
  run_user.user_name
    string    Username of the container startup user.
  run_user.group_name
    string    Group name of the container startup user.
  data_volumes.[N].category
    string    **Definition**: Extended storage type, for example, **EFS**, **OBS**, or **OBSFS**.
    **Constraints**: N/A
  data_volumes.[N].mount_path
    string    **Definition**: Directory where the storage is mounted to a notebook instance.
    **Constraints**: N/A
  data_volumes.[N].url
    string    **Definition**: Source path for mounting the storage when **category** is **OBS** or **OBSFS**.
    **Constraints**: N/A
  data_volumes.[N].status
    string    **Definition**: Storage status.
    **MOUNTING**: being mounted
    **MOUNTED**: mounted
    **UNMOUNTING**: being unmounted
    **UNMOUNTED**: unmounted
    **MOUNT_FAILED**: mounting failed
    **UNMOUNT_FAILED**: unmounting failed
    **Constraints**: N/A
  data_volumes.[N].mount_type
    string    **Definition**: Storage mount type.
    **Constraints**: N/A
  ip
    string    **Definition**: IP address of the node where the instance is located.
    **Range**: N/A
  user_vpc.vpc_id
    string    **Definition**: VPC ID.
    **Range**: N/A
  user_vpc.subnet_id
    string    **Definition**: Subnet ID.
    **Range**: N/A
  user_vpc.security_group_ids.[N]
    array<string>    **Definition**: Security group ID list.
    **Range**: N/A
  user_vpc.connect_cidrs
    string    **Definition**: Connected CIDR block list.
    **Range**: N/A
  user_vpc.port_id.[N]
    array<string>    **Definition**: NIC ID.
    **Range**: N/A
  user_vpc.port_ip
    string    **Definition**: NIC IP address.
    **Range**: N/A
  user_vpc.nat_id
    string    **Definition**: NAT ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  user_vpc.eip_id
    string    **Definition**: EIP ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  user_id
    string    **Definition**: User ID.
    **Range**: N/A
  is_need_credentials
    boolean    **Definition**: Whether to create a user secret by default. The default value is **true**.
    **Range**: N/A
  jupyter_version
    string    **Definition**: Jupyter version.
    **Range**: N/A
  tags.[N].key
    string    **Definition**: TMS tag key.
    **Range**: N/A
  tags.[N].value
    string    **Definition**: TMS tag value.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "affinity": {
    "preferred_during_scheduling_ignored_during_execution": [
      {
        "key": "kubernetes.io/hostname",
        "operator": "In",
        "values": [
          "192.168.1.1"
        ]
      }
    ],
    "required_during_scheduling_ignored_during_execution": [
      {
        "key": "kubernetes.io/hostname",
        "operator": "In",
        "values": [
          "192.168.1.1"
        ]
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
