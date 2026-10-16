# ListBridgeFunctions

This API is used to query ServiceBridge functions bound to a specified function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/servicebridge/relation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --type
    optional    string    query    ServiceBridge type.
```

## Examples

```bash
hcloud FunctionGraph ListBridgeFunctions --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].resource_id
    string    Resource ID.
  [N].func_urn
    string    Function URN.
  [N].func_name
    string    Function name.
  [N].domain_id
    string    Domain ID.
  [N].namespace
    string    Project ID.
  [N].project_name
    string    Project name.
  [N].package
    string    Group to which the function belongs. This field is defined to group functions.
  [N].runtime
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
  [N].timeout
    integer    Maximum duration the function can be executed. Value range: 3s–259,200s.
  [N].handler
    string    Handler of a function in the format of "xx.xx". It must contain a period (.).
    
    For example, for Node.js function myfunction.handler, the file name is myfunction.js, and the handler function is handler.
  [N].memory_size
    integer    Memory consumed by a function.
    
    Unit: MB.
    
    The value can be 128, 256, 512, 768, 1024, 1280, 1536, 1792, 2048, 2560, 3072, 3584 or 4096.
    
    The value ranges from 128 to 4096.
  [N].gpu_memory
    integer    GPU Memory consumed by a function.
    
    Unit: MB.
    
    The value can be 1024, 2048, 3072, 4096, 5120, 6144, 7168, 8192, 9216, 10240, 11264, 12288, 13312, 14336, 15360 or 16384.
    
    The value ranges from 1024 to 16384.
  [N].cpu
    integer    CPU resources of a function.
    
    Unit: millicore (1 core = 1000 millicores).
    
    The value of this field is proportional to that of MemorySize. By default, 100 CPU millicores are required for 128 MB memory.
  [N].code_type
    string    Function code type. Options:
    - inline: inline code.
    - zip: ZIP file.
    - obs: function code stored in an OBS bucket.
    - jar: JAR file, for Java functions.
    - Custom-Image-Swr: The function code comes from the SWR custom image.
  [N].code_url
    string    If CodeType is set to obs, enter the OBS URL of the function code package. If CodeType is not set to obs, leave this parameter blank.
  [N].code_filename
    string    Name of a function file. This parameter is mandatory only when CodeType is set to jar or zip.
  [N].code_size
    integer    Code size in bytes.
  [N].user_data
    string    Name/Value information defined for the function.
    
    These are parameter used in a function.
    
    For example, if a function needs to access a host, define Host={host_ip}. You can define a maximum of 20 such parameters, and their total length cannot exceed 4 KB.
  [N].encrypted_user_data
    string    User-defined name/value to be encrypted.
  [N].digest
    string    SHA512 hash value of function code, which is used to determine whether the function has changed.
  [N].version
    string    Function version.
  [N].image_name
    string    Internal identifier of a function version.
  [N].xrole
    string    Agency used by the function. You need to create an agency on the IAM console. This field is mandatory when a function needs to access other services.
  [N].app_xrole
    string    Agency used by the function app. You need to create an agency on the IAM console. This field is mandatory when a function needs to access other services.
  [N].description
    string    Function description.
  [N].last_modified
    string    Time when the function was last updated.
  [N].func_vpc_id
    string    VPC ID.
  [N].strategy_config.concurrency
    integer    Maximum number of instances for a single function. For v1, the value can be 0 or –1; for v2, it ranges from –1 to 1000.
  [N].strategy_config.concurrent_num
    integer    Number of concurrent requests per instance. This parameter is supported only by v2. The value ranges from 1 to 1,000.
  [N].extend_config
    string    Extended configuration.
  [N].initializer_handler
    string    Initializer of the function. It is in the format of "xx.xx" and must contain a period (.). This parameter is mandatory when the initialization function is configured. 
    
    For example, for Node.js function myfunction.initializer, the file name is myfunction.js, and the initialization function is initializer.
  [N].initializer_timeout
    integer    Maximum duration the function can be initialized. Value range: 1s–300s. This parameter is mandatory when the initialization function is configured.
  [N].pre_stop_handler
    string    The pre-stop handler of a function. The value must contain a period (.) in the format of xx.xx. ”. 
    For example, for Node.js function myfunction.pre_stop_handler, the file name is myfunction.js, and the initialization function is pre_stop_handler.
  [N].pre_stop_timeout
    integer    Maximum duration the function can be initialized. Value range: 1s–90s.
  [N].enterprise_project_id
    string    Enterprise project ID. This parameter is mandatory if you create a function as an enterprise user.
  [N].long_time
    boolean    Whether to allow a long timeout.
  [N].log_group_id
    string    Log group ID.
  [N].log_stream_id
    string    Log stream ID.
  [N].type
    string    v2 indicates an official version, and v1 indicates a deprecated version.
  [N].fail_count
    integer    Number of times that a function failed to be executed in the last day.
  [N].is_bridge_function
    boolean    Whether is bridge function.
  [N].bind_bridge_funcUrns.[N]
    array<string>    Urn list bound to the bridge function.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "code_filename": "index.js",
    "code_size": 272,
    "code_type": "inline",
    "cpu": 300,
    "digest": "decbce6939297b0b5ec6d1a23bf9c725870f5e69fc338a89a6a4029264688dc26338f56d08b6535de47f15ad538e22ca66613b9a46f807d50b687bb53fded1c6",
    "domain_id": "cff01_hk",
    "func_name": "bridge-test",
    "func_urn": "urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test",
    "handler": "test.handler",
    "image_name": "latest-191025153727@zehht",
    "initializer_handler": "index.initializer",
    "initializer_timeout": 3,
    "last_modified": "2019-10-25 15:37:27",
    "memory_size": 128,
    "namespace": "7aad83af3e8d42e99ac194e8419e2c9b",
    "package": "default",
    "pre_stop_handler": "index.pre_stop_handler",
    "pre_stop_timeout": 3,
    "project_name": "xxxxxxxx",
    "runtime": "Node.js6.10",
    "strategy_config": {
      "concurrency": 0
    },
    "timeout": 3,
    "version": "latest",
    "xrole": "cff"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
