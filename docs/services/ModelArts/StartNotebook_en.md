# StartNotebook

This API is used to start a created notebook instance. 
This API applies to the following scenarios: When you need to run a notebook instance for data processing, model training, or development, you can use this API to start a specified notebook instance. Before using this API, ensure that you have logged in to the system and have the permission to perform operations on the target notebook instance. In addition, the notebook instance must have been stopped, and configurations must be correct. After this API is called, the system starts the specified notebook instance for your use. If you do not have the permission to perform operations on the specified notebook instance or the notebook instance has not been stopped, the API will return an error message. If the specified notebook instance is not found or the startup fails, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/notebooks/{{id}}/start`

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
  --duration
    optional    integer    query    **Definition**: Running duration after startup, in milliseconds
    **Constraints**: N/A
    **Range**: 3600000 to 259200000
    **Default Value**: **3600000**
  --type
    optional    string    query    **Definition**: Auto stop type
    **Constraints**: N/A
    **Range**: Enums:
    - **TIMING**: auto stop
    - **IDLE**: stop when idle
    
    **Default Value**: **TIMING**
```

## Examples

```bash
hcloud ModelArts StartNotebook --cli-profile=profileName --project_id=value --id=value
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
  "description": "api-test",
  "feature": "NOTEBOOK",
  "flavor": "modelarts.vm.cpu.2u",
  "id": "f9937afa-4451-42db-a76b-72d624749f66",
  "image": {
    "description": "description",
    "id": "e1a07296-22a8-4f05-8bc8-e936c8e54090",
    "name": "notebook2.0-mul-kernel-cpu-cp36",
    "swr_path": "swr.xxxxx.com/atelier/notebook2.0-mul-kernel-cpu-cp36:3.3.2-release_v1",
    "tag": "3.3.2-release_v1",
    "type": "BUILD_IN"
  },
  "lease": {
    "create_at": 1638841744515,
    "duration": 6327212,
    "enable": true,
    "type": "TIMING",
    "update_at": 1638844471727
  },
  "name": "notebooks_test",
  "status": "STARTING",
  "token": "5cc60e8b-8772-7690-efd6-a5874ca387c0",
  "url": "https://authoring-modelarts-xxxxx.xxxxx.com/f9937afa-4451-42db-a76b-72d624749f66/lab",
  "volume": {
    "capacity": 50,
    "category": "EFS",
    "mount_path": "/home/ma-user/work/",
    "ownership": "MANAGED"
  },
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
