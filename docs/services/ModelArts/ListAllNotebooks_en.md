# ListAllNotebooks

This API is used to obtain information about all created notebook instances. 
This API applies to the following scenarios: When you need to know the status and resource usage of all notebook instances in the current system or manage multiple notebook instances, you can use this API to obtain related information. Before using this API, ensure that you have created a notebook instance and have the query permission. After the API is successfully called, the system returns the list of all notebook instances. Details such as the instance ID, status, and creation time can be obtained. If you do not have the access permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/notebooks/all`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --billing
    optional    string    query    **Definition**: Instance billing mode.
    **Constraints**: N/A
    **Range**: The value can be:
    - **COMPUTE**: Compute resource billing
    - **STORAGE**: Storage resource billing
    - **ALL**: All billing modes
    
    **Default Value**: N/A
  --description
    optional    string    query    **Definition**: Instance description. Fuzzy search is supported.
    **Constraints**: N/A
    **Range**: The value can contain up to 512 characters and cannot contain angle brackets (<>).
    **Default Value**: N/A
  --feature
    optional    string    query    **Definition**: Instance type
    **Constraints**: N/A
    **Range**: Enums:
    - **DEFAULT**: free CodeLab instance. Each user can create only one.
    - **NOTEBOOK**: billed instance
    
    **Default Value**: **NOTEBOOK**
  --flavor
    optional    string    query    **Definition**: Specifies the machine specification code of the instance. Fuzzy search is supported. The following flavors are for reference only. Obtain the flavors displayed on the console in the target region.
    **modelarts.vm.cpu.2u**: General-purpose Intel CPU flavor, ideal for rapid data exploration and experiments
    **modelarts.vm.cpu.8u**: General computing-plus Intel CPU flavors, ideal for compute-intensive applications
    **Constraints**: Custom dedicated resource pool flavors cannot be queried.
    **Range**: The value must be 1 to 256 characters long. Only digits, uppercase letters, lowercase letters, dots (.), underscores (_), and hyphens (-) are allowed.
    **Default Value**: N/A
  --id
    optional    string    query    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --image_id
    optional    string    query    **Definition**: ID of the image used for creating notebook instances. The ID is in UUID format. For details about how to obtain the image ID, see [[Querying Supported Images](https://support.huaweicloud.com/en-us/api-modelarts/ListImage.html)](tag:hc)[[Querying Supported Images]](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListImage.html)](tag:hk).
    **Constraints**: N/A
    **Range**: Valid image IDs obtained by calling the API for [[Querying Supported Images](https://support.huaweicloud.com/en-us/api-modelarts/ListImage.html)](tag:hc)[[Querying Supported Images](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListImage.html)](tag:hk).
    **Default Value**: N/A
  --ip
    optional    string    query    **Definition**: Node IP address.
    **Constraints**: N/A
    **Range**: A valid IPv4 address. IPv6 addresses are not supported.
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**: Number of instances displayed on each page
    **Constraints**: N/A
    **Range**: [10,20,50]
    **Default Value**: **10**
  --name
    optional    string    query    **Definition**: Instance name. Fuzzy match is supported.
    **Constraints**: N/A
    **Range**: The value can contain a maximum of 128 characters. Letters, digits, hyphens (-), and underscores (_) are allowed.
    **Default Value**: N/A
  --offset
    optional    integer    query    **Definition**: Start offset of the records on each page
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
  --owner
    optional    string    query    **Definition**: User ID of the instance. This parameter is valid only when the account is a big account or has the admin permission. Generally, the value is the ID of the current login user.
    **Constraints**: N/A
    **Range**: This value contains 32 characters. Lowercase letters and digits are allowed.
    **Default Value**: N/A
  --pool_id
    optional    string    query    **Definition**: ID of a dedicated resource pool. For details about how to obtain the ID, see [Obtaining Resource Pools](ListPools.xml).
    **Constraints**: N/A
    **Range**: This value contains 4 to 64 characters. Lowercase letters, digits, and hyphens (-) are allowed. It must start with a lowercase letter and end with a lowercase letter or digit.
    **Default Value**: N/A
  --pool_name
    optional    string    query    **Definition**: Name of a dedicated resource pool. Fuzzy search is supported.
    **Constraints**: N/A
    **Range**: The value can contain 1 to 64 characters, including digits, uppercase letters, lowercase letters, and hyphens (-).
    **Default Value**: N/A
  --sort_dir
    optional    string    query    **Definition**: Instance sorting mode
    **Constraints**: N/A
    **Range**: Enums:
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Default Value**: **DESC**
  --sort_key
    optional    string    query    **Definition**: Sorting field. Separate multiple fields with commas (,).
    **Constraints**: N/A
    **Range**: The value can contain a maximum of 128 characters. Letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default Value**: N/A
  --status
    optional    string    query    **Definition**: Instance status
    **Constraints**: N/A
    **Range**: Enums:
    - **INIT**: The instance is being initialized.
    - **CREATING**: The instance is being created.
    - **STARTING**: The instance is starting.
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
    
    **Default Value**: N/A
  --swr_path
    optional    string    query    **Definition**: SWR image path. This parameter is used for fuzzy search based on the **swr_path** attribute of the **Image** in the returned **NotebookResp** parameter.
    **Constraints**: N/A
    **Range**: The value can contain 1 to 2,048 characters, including digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), colons (:), and slashes (/).
    **Default Value**: N/A
  --tags
    optional    string    query    **Definition**: Instance tag information.
    **Constraints**: N/A
    **Range**: The value cannot start with a comma (,) or vertical bar (|), end with a comma (,), or contain consecutive vertical bars (|) or commas (,). Only Spanish, Portuguese, and special characters (_.:/=+-@) are allowed. Separate characters with commas (,) or vertical bars (|). Example: **tag_key1|tag_value1,tag_key2|tag_value2**.
    **Default Value**: N/A
  --username
    optional    string    query    **Definition**: Name of the user who creates the instance. Fuzzy match is supported.
    **Constraints**: N/A
    **Range**: The value must be 1 to 256 characters long. Only digits, uppercase letters, lowercase letters, dots (.), underscores (_), and hyphens (-) are allowed.
    **Default Value**: N/A
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. For details about how to obtain the value, see [[Obtaining Workspaces](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAllNotebooks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAllNotebooks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "billing": "value",
    "description": "value",
    "feature": "value",
    "flavor": "value",
    "id": "value",
    "image_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": "value",
    "pool_id": "value",
    "pool_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "swr_path": "value",
    "tags": "value",
    "username": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAllNotebooks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers
  data.[N].action_progress.[N].status
    string    **Definition**: Job status in a specified step.
    **Range**:
    - **WAITING**: The job is awaiting.
    - **PROCESSING**: The job is being processed.
    - **FAILED**: The job failed.
    - **COMPLETED**: The job is complete.
  data.[N].action_progress.[N].step
    integer    **Definition**: Job step.
    **Range**:
    - **1**: Prepare storage.
    - **2**: Prepare compute resources.
    - **3**: Configure the network.
    - **4**: Initialize the instance.
  data.[N].action_progress.[N].description
    string    **Definition**: Job description in a specified step.
    **Range**: N/A
  data.[N].description
    string    **Definition**: Instance description.
    **Range**: N/A
  data.[N].endpoints.[N].dev_service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].endpoints.[N].service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].endpoints.[N].uri
    string    **Definition**: Private IP address of the instance.
    **Range**: N/A
  data.[N].endpoints.[N].key_pair_names.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
  data.[N].endpoints.[N].extensions.{*}
    string    **Definition**: App-specific URL for accessing the remote development mode of the app. It includes extended configurations of the application. **key** indicates the name of the extended configuration, and **value** indicates the value of the extended configuration.
  data.[N].fail_reason
    string    **Definition**: Instance failure cause.
    **Range**: N/A
  data.[N].flavor
    string    **Definition**: Instance flavor.
    1. If you select a system specification, the returned value is the system specification code.
    2. If you select a custom specification when creating an instance, this parameter is always returned as **custom.flavor.spec.code**.
    **Range**: N/A.
  data.[N].custom_spec.gpu
    number    **Definition**: Number of GPUs of an instance.
    **Range**: N/A
  data.[N].custom_spec.gpu_type
    string    **Definition**: GPU acceleration PU of an instance.
    **Range**: N/A
  data.[N].custom_spec.cpu
    number    **Definition**: Number of CPUs of an instance.
    **Range**: The integer part can contain at most 10 digits and the decimal part can contain at most 2 digits. The value cannot be smaller than **0.4**.
  data.[N].custom_spec.memory
    number    **Definition**: Memory size of an instance.
    **Range**: The value must be an integer containing at most 10 digits, and the value cannot be smaller than **513**.
  data.[N].custom_spec.arch
    string    **Definition**: CPU architecture of an instance.
    **Range**: The value can be:
    
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
  data.[N].custom_spec.category
    string    **Definition**: Specification type of an instance.
    **Range**: The value can be:
    
    - **CPU**
    - **GPU**
  data.[N].custom_spec.resource_flavor
    string    **Definition**: Specifications of the target resource pool node selected for the instance.
    **Range**: N/A
  data.[N].id
    string    **Definition**: Instance ID.
    **Range**: N/A
  data.[N].image.arch
    string    **Definition**: Processor architecture supported by the image.
    **Range**
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
  data.[N].image.create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  data.[N].image.description
    string    **Definition**: Image description.
    **Range**: Up to 512 characters
  data.[N].image.dev_services.[N]
    array<string>    **Definition**: Services supported by the image.
    **Range**:
    - **NOTEBOOK**: You can access a notebook instance using HTTPS.
    - **SSH**: You can remotely access a notebook instance from a local IDE through SSH.
  data.[N].image.id
    string    **Definition**: ID of the image used for creating notebook instances. The ID is in Universally Unique Identifier (UUID) format. For details, see [Querying Supported Images](ListImage.xml).
    **Range**: N/A
  data.[N].image.name
    string    **Definition**: Image name.
    **Range**: The name can contain a maximum of 512 characters. Lowercase letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  data.[N].image.namespace
    string    **Definition**: Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
    **Range**: N/A
  data.[N].image.origin
    string    **Definition**: Image source.
    **Range**:
    - **CUSTOMIZE**: custom image
    - **IMAGE_SAVE**: image saved by a notebook instance
  data.[N].image.resource_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  data.[N].image.service_type
    string    **Definition**: Supported image types.
    **Range**:
    - **COMMON**: common image
    - **INFERENCE**: image used for inference
    - **TRAIN**: image used for training
    - **DEV**: image used for development and debugging
    - **UNKNOWN**: image whose supported services are not specified
  data.[N].image.size
    integer    **Definition**: Image size, in KB.
    **Range**: N/A
  data.[N].image.status
    string    **Definition**: Image status.
    **Range**:
    - **INIT**: The image is being initialized.
    - **CREATING**: The image is being saved. In this case, the notebook instance is unavailable.
    - **CREATE_FAILED**: Saving the image failed.
    - **ERROR**: An error occurs.
    - **DELETED**: The image has been deleted.
    - **ACTIVE**: The image has been saved, which you can view on the SWR console and use to create notebook instances.
  data.[N].image.status_message
    string    **Definition**: Build information during image saving.
    **Range**: N/A
  data.[N].image.support_res_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  data.[N].image.swr_path
    string    **Definition**: SWR image path.
    **Range**: N/A
  data.[N].image.tag
    string    **Definition**: Image tag.
    **Range**: N/A
  data.[N].image.type
    string    **Definition**: Image type.
    **Range**:
    - **BUILD_IN**: built-in system image
    - **DEDICATED**: image you have saved
  data.[N].image.update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  data.[N].image.visibility
    string    **Definition**: Image visibility.
    **Range**:
    - **PRIVATE**: private image
    - **PUBLIC**: All users can perform read-only operations based on **image_id**.
  data.[N].image.workspace_id
    string    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  data.[N].image.flavor_type
    string    **Definition**: Resource type of the image.
    **Range**:
    - **ASCEND_SNT9**: 910 chip
    - **ASCEND_SNT9B**: 910B chip
    - **ASCEND_SNT3**: 310 chip
  data.[N].image.swr_instance_id
    string    **Definition**: Enterprise edition SWR repository ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].image.show_name
    string    **Definition**: Image display name. This parameter is available only for preset images.
  data.[N].image.show_tag
    string    **Definition**: Image display version. This parameter is available only for preset images.
  data.[N].image.tags.[N].key
    string    **Definition**: TMS tag key.
    **Range**: N/A
  data.[N].image.tags.[N].value
    string    **Definition**: TMS tag value.
    **Range**: N/A
  data.[N].lease.create_at
    integer    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  data.[N].lease.duration
    integer    **Definition**: Instance runtime, which is calculated based on the instance creation time. If the instance creation time plus the runtime is greater than the current time, the system automatically stops the instance.
    **Range**: N/A
  data.[N].lease.enable
    boolean    **Definition**: Specifies whether to enable auto stop.
    **Range**: Boolean
    - **true**: Auto stop is enabled.
    - **false**: Auto stop is disabled.
  data.[N].lease.type
    string    **Definition**: Auto stop type.
    **Range**:
    - **TIMING**: auto stop
    - **IDLE**: stop when idle
  data.[N].lease.update_at
    integer    **Definition**: Time (UTC) when the instance is last updated (excluding liveness check), accurate to millisecond.
    **Range**: N/A
  data.[N].name
    string    **Definition**: Instance name.
    **Range**: N/A
  data.[N].pool.id
    string    **Definition**: Dedicated resource pool ID.
    **Range**: N/A
  data.[N].pool.name
    string    **Definition**: Dedicated resource pool name.
    **Range**: N/A
  data.[N].status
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
  data.[N].token
    string    **Description**: Token used for notebook authentication.
    **Range**: N/A
  data.[N].url
    string    **Definition**: URL for accessing the instance.
    **Range**: N/A
  data.[N].volume.capacity
    integer    **Definition**: Storage capacity.
    **Range**: The default value is 5 GB for EVS and 50 GB for EFS. The maximum value is 4,096 GB.
  data.[N].volume.category
    string    **Definition**: Supported storage type. For details about the differences between the storage types, see [Selecting Storage in DevEnviron](https://support.huaweicloud.com/intl/en-us/usermanual-standard-modelarts/devtool-modelarts_0004.html#section5)](tag:hk)["Selecting Storage in DevEnviron" in *User Guide*](tag:fcs,fcs-super).
    **Range**:
    - **SFS**
    - **EVS**
    - **OBS**
    - **OBSFS**: parallel file system
    - **EFS**: SFS Turbo
  data.[N].volume.mount_path
    string    **Definition**: Directory of the notebook instance to which the storage is mounted. Currently, the directory is **/home/ma-user/work/**.
    **Range**: N/A
  data.[N].volume.ownership
    string    **Definition**: Resource owner.
    **Range**:
    - **MANAGED**: Resources are managed by the service.
    - **DEDICATED**: Resources are managed by the user account. This mode is supported only when the instance category is **EFS**.
  data.[N].volume.status
    string    **Definition**: EVS disk capacity expansion status, which is **RESIZING** during capacity expansion and does not affect the instance.
    **Range**: N/A
  data.[N].volume.id
    string    **Definition**: EFS disk ID or OBS storage ID. This parameter is returned only when extended storage is used.
    **Range**: N/A
  data.[N].volume.read_only
    boolean    **Definition**: Whether the mounting directory of extended storage is read-only.
    **Range**: N/A
  data.[N].volume.dew_secret_name
    string    **Definition**: Name of the AK/SK secret stored in DEW.
    **Range**: N/A
  data.[N].volume.evs_sku_code
    string    **Definition**: SKU code of EVS storage.
    **Range**: N/A
  data.[N].volume.uri
    string    **Definition**: Source path for mounting the storage when **category** is **EFS**, **OBS**, or **OBSFS**.
    **Range**: N/A
  data.[N].volume.mount_type
    string    **Definition**: Storage mount type.
    **Range**: The value can be:
    
    - **STATIC**: Storage cannot be mounted or unmounted when the instance is running.
    - **DYNAMIC**: Storage can be mounted and unmounted when the instance is running.
  data.[N].workspace_id
    string    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  data.[N].feature
    string    **Definition**: Instance type.
    **Range**:
    - **DEFAULT**: free CodeLab instance. Each user can create only one.
    - **NOTEBOOK**: billed instance.
  data.[N].billing_items.[N]
    array<string>    **Definition**: Billing resource type. **Range**:
    - **STORAGE**: Storage resource billing
    - **COMPUTE**: Computing resources billing
    - **ALL**: All billing types
  data.[N].user.id
    string    **Definition**: User ID.
    **Range**: N/A
  data.[N].user.name
    string    **Definition**: Username.
    **Range**: N/A
  data.[N].user.domain.id
    string    **Definition**: Account ID.
    **Range**: N/A
  data.[N].user.domain.name
    string    **Definition**: Account name.
    **Range**: N/A
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].key
    string    **Definition**: Affinity description. Both default labels and custom labels are supported. For details about the default node labels, see [Managing Node Labels](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[Managing Node Labels](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk).
    **Constraints**: Labels are key-value pairs. A valid label key consists of two segments: prefix (optional) and name, which are separated by a slash (/).
    **Range**: The name segment is mandatory and must be less than or equal to 63 characters. It must start and end with a letter or digit and only contain letters, digits, hyphens (-), underscores (_), and periods (.). The prefix is optional. If specified, the prefix must be a DNS subdomain: a series of DNS labels separated by periods (.), with a total of no more than 253 characters, followed by a slash (/). For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
    **Default Value**: N/A.
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].operator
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
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].values.[N]
    array<string>    **Definition**: When configuring node affinity, enter the value of the node label.
    Constraints: The value must be 63 characters or fewer (can be empty). If the label value is not empty, the value must start and end with a letter or digit and can contain hyphens (-), underscores (_), periods (.), letters, or digits.
    For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].weight
    integer    Weight value of the weak affinity node. The value ranges from 0 to 100. The value is **NULL** for strong affinity and optional for weak affinity.
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].key
    string    **Definition**: Affinity description. Both default labels and custom labels are supported. For details about the default node labels, see [Managing Node Labels](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[Managing Node Labels](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk).
    **Constraints**: Labels are key-value pairs. A valid label key consists of two segments: prefix (optional) and name, which are separated by a slash (/).
    **Range**: The name segment is mandatory and must be less than or equal to 63 characters. It must start and end with a letter or digit and only contain letters, digits, hyphens (-), underscores (_), and periods (.). The prefix is optional. If specified, the prefix must be a DNS subdomain: a series of DNS labels separated by periods (.), with a total of no more than 253 characters, followed by a slash (/). For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
    **Default Value**: N/A.
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].operator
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
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].values.[N]
    array<string>    **Definition**: When configuring node affinity, enter the value of the node label.
    Constraints: The value must be 63 characters or fewer (can be empty). If the label value is not empty, the value must start and end with a letter or digit and can contain hyphens (-), underscores (_), periods (.), letters, or digits.
    For details, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].weight
    integer    Weight value of the weak affinity node. The value ranges from 0 to 100. The value is **NULL** for strong affinity and optional for weak affinity.
  data.[N].run_user.uid
    integer    User ID of the container startup user.
  data.[N].run_user.gid
    integer    Group ID of the container startup user.
  data.[N].run_user.user_name
    string    Username of the container startup user.
  data.[N].run_user.group_name
    string    Group name of the container startup user.
  data.[N].data_volumes.[N].category
    string    **Definition**: Extended storage type, for example, **EFS**, **OBS**, or **OBSFS**.
    **Constraints**: N/A
  data.[N].data_volumes.[N].mount_path
    string    **Definition**: Directory where the storage is mounted to a notebook instance.
    **Constraints**: N/A
  data.[N].data_volumes.[N].url
    string    **Definition**: Source path for mounting the storage when **category** is **OBS** or **OBSFS**.
    **Constraints**: N/A
  data.[N].data_volumes.[N].status
    string    **Definition**: Storage status.
    **MOUNTING**: being mounted
    **MOUNTED**: mounted
    **UNMOUNTING**: being unmounted
    **UNMOUNTED**: unmounted
    **MOUNT_FAILED**: mounting failed
    **UNMOUNT_FAILED**: unmounting failed
    **Constraints**: N/A
  data.[N].data_volumes.[N].mount_type
    string    **Definition**: Storage mount type.
    **Constraints**: N/A
  data.[N].ip
    string    **Definition**: IP address of the node where the instance is located.
    **Range**: N/A
  data.[N].user_vpc.vpc_id
    string    **Definition**: VPC ID.
    **Range**: N/A
  data.[N].user_vpc.subnet_id
    string    **Definition**: Subnet ID.
    **Range**: N/A
  data.[N].user_vpc.security_group_ids.[N]
    array<string>    **Definition**: Security group ID list.
    **Range**: N/A
  data.[N].user_vpc.connect_cidrs
    string    **Definition**: Connected CIDR block list.
    **Range**: N/A
  data.[N].user_vpc.port_id.[N]
    array<string>    **Definition**: NIC ID.
    **Range**: N/A
  data.[N].user_vpc.port_ip
    string    **Definition**: NIC IP address.
    **Range**: N/A
  data.[N].user_vpc.nat_id
    string    **Definition**: NAT ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].user_vpc.eip_id
    string    **Definition**: EIP ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].user_id
    string    **Definition**: User ID.
    **Range**: N/A
  data.[N].is_need_credentials
    boolean    **Definition**: Whether to create a user secret by default. The default value is **true**.
    **Range**: N/A
  data.[N].jupyter_version
    string    **Definition**: Jupyter version.
    **Range**: N/A
  data.[N].tags.[N].key
    string    **Definition**: TMS tag key.
    **Range**: N/A
  data.[N].tags.[N].value
    string    **Definition**: TMS tag value.
    **Range**: N/A
  pages
    integer    **Definition**: Total number of pages.
    **Range**: Positive integers
  size
    integer    **Definition**: Number of records on each page.
    **Range**: Positive integers
  total
    integer    **Definition**: Total number of records.
    **Range**: Non-negative integers
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 0,
  "data": [
    {
      "description": "api-test",
      "feature": "DEFAULT",
      "flavor": "modelarts.vm.cpu.free",
      "id": "f9937afa-ca78-45b6-bc12-7ecf42553c48",
      "image": {
        "id": "e1a07296-22a8-4f05-8bc8-e936c8e54090",
        "name": "notebook2.0-mul-kernel-cpu-cp36",
        "swr_path": "swr.xxxxx.com/atelier/notebook2.0-mul-kernel-cpu-cp36:3.3.2-release_v1",
        "type": "BUILD_IN"
      },
      "lease": {
        "create_at": 1638841805439,
        "duration": 3600000,
        "enable": true,
        "update_at": 1638841805439
      },
      "name": "notebook_5ee4bf0e",
      "status": "CREATING",
      "token": "58ba50c6-e8ff-245c-4840-49e51aa70737",
      "volume": {
        "capacity": 50,
        "category": "EVS",
        "mount_path": "/home/ma-user/work/",
        "ownership": "MANAGED"
      },
      "workspace_id": "0"
    },
    {
      "description": "api-test",
      "feature": "NOTEBOOK",
      "flavor": "modelarts.vm.cpu.2u",
      "id": "f9937afa-4451-42db-a76b-72d624749f66",
      "image": {
        "id": "e1a07296-22a8-4f05-8bc8-e936c8e54090",
        "name": "notebook2.0-mul-kernel-cpu-cp36",
        "swr_path": "swr.xxxxx.com/atelier/notebook2.0-mul-kernel-cpu-cp36:3.3.2-release_v1",
        "type": "BUILD_IN"
      },
      "lease": {
        "create_at": 1638841744515,
        "duration": 3600000,
        "enable": true,
        "update_at": 1638841744515
      },
      "name": "notebooks_test",
      "status": "CREATING",
      "token": "3eff13f2-3d70-5456-6dc7-e3f99f562022",
      "volume": {
        "capacity": 50,
        "category": "EVS",
        "mount_path": "/home/ma-user/work/",
        "ownership": "MANAGED"
      },
      "workspace_id": "0"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
