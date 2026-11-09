# UpdateFunctionConfig

This API is used to modify the metadata of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --func_name
    required    string    body    Function name.
  --handler
    required    string    body    Handler of a function in the format of "xx.xx". It must contain a period (.).
    
    For example, for Node.js function myfunction.handler, the file name is myfunction.js, and the handler function is handler.
  --memory_size
    required    integer    body    Memory consumed by a function.
    
    Unit: MB.
    
    The value can be 128, 256, 512, 768, 1024, 1280, 1536, 1792, 2048, 2560, 3072, 3584 or 4096.
    
    The value ranges from 128 to 4096.
  --runtime
    required    string    body    Environment for executing a function. Options:
    - Java8
    - Java11
    - Java17
    - Python2.7
    - Python3.6
    - Python3.9
    - Python3.10
    - Go1.8
    - Go1.x
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - Node.js16.17
    - Node.js18.15
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - C#(.NET Core 6.0)
    - Custom
    - PHP7.3
    - PHP8.3
    - Cangjie1.0
    - http
    - Custom Image
  --timeout
    required    integer    body    Maximum duration the function can be executed. Value range: 3s–259,200s.
  --app_xrole
    optional    string    body    Execution agency. You can optimize performance by configuring a separate agency for function execution, otherwise, the same agency is used for both execution and configuration.
  --custom_image.args
    optional    string    body    Command line parameter for starting a container image.
  --custom_image.command
    optional    string    body    Command for starting a container image.
  --custom_image.enabled
    optional    boolean    body    Whether to enable this feature.
  --custom_image.gid
    optional    string    body    User group ID of an image container.
  --custom_image.image
    optional    string    body    Image address.
  --custom_image.is_public
    optional    boolean    body    Whether the image is a public image.
  --custom_image.uid
    optional    string    body    User ID of an image container.
  --custom_image.working_dir
    optional    string    body    Working directory of an image container.
  --description
    optional    string    body    Function description.
  --domain_names
    optional    string    body    Private domain name.
  --enable_auth_in_header
    optional    boolean    body    Whether to allow authentication information in the request header.
  --enable_class_isolation
    optional    boolean    body    Indicates whether to enable class isolation. This parameter can be configured only in Java. Enable to dump logs to Kafka and improve class loading efficiency. However, this may cause compatibility issues.
  --enable_dynamic_memory
    optional    boolean    body    Whether to enable dynamic memory allocation.
  --enable_lts_log
    optional    boolean    body    Whether to enable the log function.
  --encrypted_user_data
    optional    string    body    User-defined name/value to be encrypted.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is mandatory if you create a function as an enterprise user.
  --ephemeral_storage
    optional    integer    body    Ephemeral storage. By default, the /tmp directory of each function is 512 MB. You can increase the size to 10,240 MB (10 GB) if necessary.
  --extend_config
    optional    string    body    Extended configuration.
  --func_vpc.cidr
    optional    string    body    Subnet mask.
  --func_vpc.domain_id
    optional    string    body    Domain name ID.
  --func_vpc.gateway
    optional    string    body    Gateway.
  --func_vpc.is_safety
    optional    boolean    body    Whether to enable secure access. 
    When enabled, you need to configure the VPCEP network yourself, but it can provide more secure VPC connection access and open the internal network domain name. 
    Note: Once enabled, it cannot be disabled.
  --func_vpc.namespace
    optional    string    body    Project ID.
  --func_vpc.security_groups.[N]
    optional    array<string>    body    Security Groups
  --func_vpc.subnet_id
    optional    string    body    Subnet ID.
  --func_vpc.subnet_name
    optional    string    body    Subnet name.
  --func_vpc.vpc_id
    optional    string    body    VPC ID.
  --func_vpc.vpc_name
    optional    string    body    VPC name.
  --gpu_memory
    optional    integer    body    GPU Memory consumed by a function.
    
    Unit: MB.
    
    The value can be 1024, 2048, 3072, 4096, 5120, 6144, 7168, 8192, 9216, 10240, 11264, 12288, 13312, 14336, 15360 or 16384.
    
    The value ranges from 1024 to 16384.
  --gpu_type
    optional    string    body    GPU type.
  --heartbeat_handler
    optional    string    body    Entry of the heartbeat function in the format of "xx.xx". It must contain a period (.).This parameter can be configured only in Java. 
    The heartbeat function entry must be in the same file as your function handler. This parameter is mandatory when the heartbeat function is enabled.
  --initializer_handler
    optional    string    body    Initializer of the function. It is in the format of "xx.xx" and must contain a period (.). This parameter is mandatory when the initialization function is configured. 
    
    For example, for Node.js function myfunction.initializer, the file name is myfunction.js, and the initialization function is initializer.
  --initializer_timeout
    optional    integer    body    Maximum duration the function can be initialized. Value range: 1s–300s. This parameter is mandatory when the initialization function is configured.
  --is_stateful_function
    optional    boolean    body    Whether stateful functions are supported. If they are supported, set this parameter to true. This parameter is supported in FunctionGraph v2.
  --log_config.group_id
    optional    string    body    Log group ID.
  --log_config.group_name
    optional    string    body    Log group name.
  --log_config.stream_id
    optional    string    body    Log stream ID.
  --log_config.stream_name
    optional    string    body    Log stream name.
  --lts_custom_tag.{*}
    optional    string    body    Custom log tag. You can use these tags to filter function logs in LTS.
  --mount_config.func_mounts.[N].local_mount_path
    optional    string    body    Function access path. This parameter is mandatory when func_mounts is not empty.
  --mount_config.func_mounts.[N].mount_resource
    optional    string    body    ID of the mounted resource (cloud service ID). This parameter is mandatory when func_mounts is not empty.
  --mount_config.func_mounts.[N].mount_share_path
    optional    string    body    Remote mount path. For example, 192.168.0.12:/data. This parameter is mandatory if mount_type is set to ecs.
  --mount_config.func_mounts.[N].mount_type
    optional    string    body    Mount type. The value can be sfs, sfsTurbo, or ecs. This parameter is mandatory when func_mounts is not empty.
  --mount_config.mount_user.user_group_id
    optional    integer    body    User group ID, a non-0 integer from –1 to 65534.
  --mount_config.mount_user.user_id
    optional    integer    body    User ID, a non-0 integer from –1 to 65534.
  --network_controller.disable_public_network
    optional    boolean    body    Disable access public network.
  --network_controller.trigger_access_vpcs.[N].vpc_id
    optional    string    body    VPC ID.
  --network_controller.trigger_access_vpcs.[N].vpc_name
    optional    string    body    VPC name.
  --peering_cidr
    optional    string    body    VPC CIDR block. Enter the VPC CIDR block used in the code to check whether it conflicts with FunctionGraph's VPC CIDR block. Seperate blocks with semicolons (;) and enter a maximum of 5 blocks.
  --pre_stop_handler
    optional    string    body    The pre-stop handler of a function. The value must contain a period (.) in the format of xx.xx. ”. 
    For example, for Node.js function myfunction.pre_stop_handler, the file name is myfunction.js, and the initialization function is pre_stop_handler.
  --pre_stop_timeout
    optional    integer    body    Maximum duration the function can be initialized. Value range: 1s–90s.
  --restore_hook_handler
    optional    string    body    Restore hook entry for cold start of a function in snapshot mode. Only Java is supported. 
    
    The rule is xx.xx, which must contain periods (.), for example, com.huawei.demo.Test.restoreHook.
  --restore_hook_timeout
    optional    integer    body    Timeout interval for the restore hook to start the snapshot cold. 
    
    The timeout function will be forcibly stopped. The value ranges from 1 to 300 seconds.
  --strategy_config.concurrency
    optional    integer    body    Maximum number of instances for a single function. For v1, the value can be 0 or –1; for v2, it ranges from –1 to 1000.
  --strategy_config.concurrent_num
    optional    integer    body    Number of concurrent requests per instance. This parameter is supported only by v2. The value ranges from 1 to 1,000.
  --user_data
    optional    string    body    Name/Value information defined for the function.
    
    These are parameter used in a function.
    
    For example, if a function needs to access a host, define Host={host_ip}. You can define a maximum of 20 such parameters, and their total length cannot exceed 4 KB.
  --user_data_encrypt_kms_key_id
    optional    string    body    KMS master key ID used for user data encryption.
  --xrole
    optional    string    body    Agency used by the function. You need to create an agency on the IAM console. This field is mandatory when a function needs to access other services. After specifying a function execution agency, you can use the context method in the function handler to obtain a token, an AK, and an SK for accessing other cloud services. No agency is required if FunctionGraph does not access any cloud services.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph UpdateFunctionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateFunctionConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_xrole": "string",
    "custom_image": {
      "args": "string",
      "command": "string",
      "enabled": true,
      "gid": "string",
      "image": "string",
      "is_public": true,
      "uid": "string",
      "working_dir": "string"
    },
    "description": "string",
    "domain_names": "[{\"id\":\"8abf68937e009217017e7a90195437cc\",\"domain_name\":\"test.com.\"}]",
    "enable_auth_in_header": true,
    "enable_class_isolation": true,
    "enable_dynamic_memory": true,
    "enable_lts_log": true,
    "encrypted_user_data": "string",
    "enterprise_project_id": "string",
    "ephemeral_storage": 512,
    "extend_config": "string",
    "func_name": "string",
    "func_vpc": {
      "cidr": "string",
      "domain_id": "string",
      "gateway": "string",
      "is_safety": true,
      "namespace": "string",
      "security_groups": [
        {}
      ],
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    },
    "gpu_memory": 0,
    "gpu_type": "nvidia-a30",
    "handler": "string",
    "heartbeat_handler": "string",
    "initializer_handler": "string",
    "initializer_timeout": 0,
    "is_stateful_function": true,
    "log_config": {
      "group_id": "string",
      "group_name": "string",
      "stream_id": "string",
      "stream_name": "string"
    },
    "lts_custom_tag": {
      "{*}": "value"
    },
    "memory_size": 0,
    "mount_config": {
      "func_mounts": [
        {
          "local_mount_path": "string",
          "mount_resource": "string",
          "mount_share_path": "string",
          "mount_type": "string"
        }
      ],
      "mount_user": {
        "user_group_id": 0,
        "user_id": 0
      }
    },
    "network_controller": {
      "disable_public_network": true,
      "trigger_access_vpcs": [
        {
          "vpc_id": "string",
          "vpc_name": "string"
        }
      ]
    },
    "peering_cidr": "string",
    "pre_stop_handler": "string",
    "pre_stop_timeout": 0,
    "restore_hook_handler": "string",
    "restore_hook_timeout": 0,
    "runtime": "Java8",
    "strategy_config": {
      "concurrency": 0,
      "concurrent_num": 0
    },
    "timeout": 0,
    "user_data": "{\"host\":\"192.168.0.1\"}",
    "user_data_encrypt_kms_key_id": "string",
    "xrole": "string"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph UpdateFunctionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  func_id
    string    Function ID, which uniquely identifies a function.
  resource_id
    string    Function resource ID.
  func_urn
    string    Function URN.
  func_name
    string    Function name.
  domain_id
    string    Domain ID.
  namespace
    string    Project ID.
  project_name
    string    Project name.
  package
    string    Group to which the function belongs. This field is defined to group functions.
  runtime
    string    Environment for executing a function. Options:
    - Java8
    - Java11
    - Java17
    - Python2.7
    - Python3.6
    - Python3.9
    - Python3.10
    - Go1.8
    - Go1.x
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - Node.js16.17
    - Node.js18.15
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - C#(.NET Core 6.0)
    - Custom
    - PHP7.3
    - PHP8.3
    - Cangjie1.0
    - http
    - Custom Image
  timeout
    integer    Maximum duration the function can be executed. Value range: 3s–259,200s.
  handler
    string    Handler of a function in the format of "xx.xx". It must contain a period (.).
    
    For example, for Node.js function myfunction.handler, the file name is myfunction.js, and the handler function is handler.
  memory_size
    integer    Memory consumed by a function.
    
    Unit: MB.
    
    The value can be 128, 256, 512, 768, 1024, 1280, 1536, 1792, 2048, 2560, 3072, 3584 or 4096.
    
    The value ranges from 128 to 4096.
  gpu_memory
    integer    GPU Memory consumed by a function.
    
    Unit: MB.
    
    The value can be 1024, 2048, 3072, 4096, 5120, 6144, 7168, 8192, 9216, 10240, 11264, 12288, 13312, 14336, 15360 or 16384.
    
    The value ranges from 1024 to 16384.
  cpu
    integer    CPU resources of a function.
    
    Unit: millicore (1 core = 1000 millicores).
    
    The value of this field is proportional to that of MemorySize. By default, 100 CPU millicores are required for 128 MB memory.
  code_type
    string    Function code type. Options:
    - inline: inline code.
    - zip: ZIP file.
    - obs: function code stored in an OBS bucket.
    - jar: JAR file, for Java functions.
    - Custom-Image-Swr: The function code comes from the SWR custom image.
  code_url
    string    If CodeType is set to obs, enter the OBS URL of the function code package. If CodeType is not set to obs, leave this parameter blank.
  code_filename
    string    Name of a function file. This parameter is mandatory only when CodeType is set to jar or zip.
  code_size
    integer    Code size in bytes.
  user_data
    string    Name/Value information defined for the function.
    
    These are parameter used in a function.
    
    For example, if a function needs to access a host, define Host={host_ip}. You can define a maximum of 20 such parameters, and their total length cannot exceed 4 KB.
  encrypted_user_data
    string    User-defined name/value to be encrypted.
  digest
    string    SHA512 hash value of function code, which is used to determine whether the function has changed.
  version
    string    Function version, which is automatically generated by the system. The version name is in the format of "vYYYYMMDD-HHMMSS" (v+year/month/day-hour/minute/second).
  image_name
    string    Internal identifier of a function version.
  xrole
    string    Agency used by the function. You need to create an agency on the IAM console. This field is mandatory when a function needs to access other services. After specifying a function execution agency, you can use the context method in the function handler to obtain a token, an AK, and an SK for accessing other cloud services. No agency is required if FunctionGraph does not access any cloud services.
  app_xrole
    string    Execution agency. You can optimize performance by configuring a separate agency for function execution, otherwise, the same agency is used for both execution and configuration.
  description
    string    Function description.
  last_modified
    string    Time when the function was last updated.
  ephemeral_storage
    integer    Ephemeral storage. By default, the /tmp directory of each function is 512 MB. You can increase the size to 10,240 MB (10 GB) if necessary.
  func_vpc.domain_id
    string    Domain name ID.
  func_vpc.namespace
    string    Project ID.
  func_vpc.vpc_name
    string    VPC name.
  func_vpc.vpc_id
    string    VPC ID.
  func_vpc.subnet_name
    string    Subnet name.
  func_vpc.subnet_id
    string    Subnet ID.
  func_vpc.cidr
    string    Subnet mask.
  func_vpc.gateway
    string    Gateway.
  func_vpc.security_groups.[N]
    array<string>    Security Groups
  func_vpc.is_safety
    boolean    Whether to enable secure access. 
    When enabled, you need to configure the VPCEP network yourself, but it can provide more secure VPC connection access and open the internal network domain name. 
    Note: Once enabled, it cannot be disabled.
  peering_cidr
    string    VPC CIDR block. Enter the VPC CIDR block used in the code to check whether it conflicts with FunctionGraph's VPC CIDR block. Seperate blocks with semicolons (;) and enter a maximum of 5 blocks.
  mount_config.mount_user.user_id
    integer    User ID, a non-0 integer from –1 to 65534.
  mount_config.mount_user.user_group_id
    integer    User group ID, a non-0 integer from –1 to 65534.
  mount_config.func_mounts.[N].mount_type
    string    Mount type. The value can be sfs, sfsTurbo, or ecs. This parameter is mandatory when func_mounts is not empty.
  mount_config.func_mounts.[N].mount_resource
    string    ID of the mounted resource (cloud service ID). This parameter is mandatory when func_mounts is not empty.
  mount_config.func_mounts.[N].mount_share_path
    string    Remote mount path. For example, 192.168.0.12:/data. This parameter is mandatory if mount_type is set to ecs.
  mount_config.func_mounts.[N].local_mount_path
    string    Function access path. This parameter is mandatory when func_mounts is not empty.
  strategy_config.concurrency
    integer    Maximum number of instances for a single function. For v1, the value can be 0 or –1; for v2, it ranges from –1 to 1000.
  strategy_config.concurrent_num
    integer    Number of concurrent requests per instance. This parameter is supported only by v2. The value ranges from 1 to 1,000.
  dependencies.[N].id
    string    Dependency version ID.
  dependencies.[N].owner
    string    Domain ID of the dependency owner.
  dependencies.[N].link
    string    URL of the dependency on OBS.
  dependencies.[N].runtime
    string    Environment for executing a function. Options:
    - Java8
    - Java11
    - Java17
    - Python2.7
    - Python3.6
    - Python3.9
    - Python3.10
    - Go1.8
    - Go1.x
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - Node.js16.17
    - Node.js18.15
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - C#(.NET Core 6.0)
    - Custom
    - PHP7.3
    - PHP8.3
    - Cangjie1.0
    - http
    - Custom Image
  dependencies.[N].etag
    string    MD5 value of a dependency.
  dependencies.[N].size
    integer    Dependency size.
  dependencies.[N].name
    string    Dependence name.
  dependencies.[N].description
    string    Dependency description.
  dependencies.[N].file_name
    string    File name of a dependency package (ZIP).
  dependencies.[N].version
    integer    Dependency version ID.
  dependencies.[N].dep_id
    string    Dependency ID.
  dependencies.[N].last_modified
    integer    Time when the function was last updated.
  initializer_handler
    string    Initializer of the function. It is in the format of "xx.xx" and must contain a period (.). This parameter is mandatory when the initialization function is configured. 
    
    For example, for Node.js function myfunction.initializer, the file name is myfunction.js, and the initialization function is initializer.
  initializer_timeout
    integer    Maximum duration the function can be initialized. Value range: 1s–300s. This parameter is mandatory when the initialization function is configured.
  pre_stop_handler
    string    The pre-stop handler of a function. The value must contain a period (.) in the format of xx.xx. ”. 
    For example, for Node.js function myfunction.pre_stop_handler, the file name is myfunction.js, and the initialization function is pre_stop_handler.
  pre_stop_timeout
    integer    Maximum duration the function can be initialized. Value range: 1s–90s.
  enterprise_project_id
    string    Enterprise project ID. This parameter is mandatory if you create a function as an enterprise user.
  long_time
    boolean    Whether to allow a long timeout.
  log_group_id
    string    Log group ID.
  log_stream_id
    string    Log stream ID.
  type
    string    v2 indicates an official version, and v1 indicates a deprecated version.
  enable_cloud_debug
    string    Whether to enable cloud debugging to adapt to the CloudDebug scenario. (discarded)
  enable_dynamic_memory
    boolean    Whether to enable dynamic memory allocation.
  is_stateful_function
    boolean    Whether stateful functions are supported. This parameter is supported in FunctionGraph v2.
  domain_names
    string    Private domain name configured for resolution.
  enable_auth_in_header
    boolean    Whether to add authentication information to request header for custom image-based functions. (This parameter cannot be modified when creating a function.)
  custom_image.enabled
    boolean    Whether to enable this feature.
  custom_image.image
    string    Image address.
  custom_image.command
    string    Command for starting a container image.
  custom_image.args
    string    Command line parameter for starting a container image.
  custom_image.working_dir
    string    Working directory of an image container.
  custom_image.uid
    string    User ID of an image container.
  custom_image.gid
    string    User group ID of an image container.
  custom_image.is_public
    boolean    Whether the image is a public image.
  is_return_stream
    boolean    Whether to return stream data. (discarded)
  enable_lts_log
    boolean    Whether to enable the log function.
  lts_custom_tag.{*}
    string    Custom log tag. You can use these tags to filter function logs in LTS.
  user_data_encrypt_kms_key_id
    string    KMS master key ID used for user data encryption.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code_filename": "index.js",
  "code_size": 272,
  "code_type": "inline",
  "cpu": 300,
  "digest": "faa825575c45437cddd4e369bea69893bcbe195d478178462ad90984fe72993f3f59d15f41c5373f807f3e05fb9af322c55dabeb16565c386e402413458e6068",
  "domain_id": "14ee2e3501124efcbca7998baa24xxxx",
  "func_code": {},
  "func_name": "test",
  "func_urn": "urn:fss:xxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test",
  "handler": "fssExampleCsharp2.1::fssExampleCsharp21.Program::MyFunc",
  "image_name": "latest-191025153727@zehht",
  "last_modified": "2019-10-25T15:37:27+08:00",
  "last_modified_utc": 1571989047,
  "memory_size": 128,
  "mount_config": {
    "func_mounts": [
      {
        "local_mount_path": "/mnt",
        "mount_resource": "268xxx-d3xx-4cxx-98xx-d1dbxxx",
        "mount_type": "sfsTurbo"
      }
    ],
    "mount_user": {
      "user_group_id": -1,
      "user_id": -1
    }
  },
  "namespace": "46b6f338fc3445b8846c71dfb1fbxxxx",
  "package": "default",
  "project_name": "xxxxxx",
  "runtime": "Node.js6.10",
  "strategy_config": {
    "concurrency": 0
  },
  "timeout": 3,
  "user_data": "{\"host\":\"192.168.0.1\"}",
  "version": "latest"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
