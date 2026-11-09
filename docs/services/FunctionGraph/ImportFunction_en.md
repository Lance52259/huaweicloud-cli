# ImportFunction

This API is used to import a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_code
    required    string    body    Function code. The code must be encoded using Base64.
  --file_name
    required    string    body    File name.
  --file_type
    required    string    body    File type.
  --func_name
    required    string    body    Function name.
  --package
    optional    string    body    App name. The default value is default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ImportFunction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ImportFunction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_code": "xxxxxxxxxxx==",
    "file_name": "test.zip",
    "file_type": "zip",
    "func_name": "test",
    "package": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ImportFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  digest
    string    SHA512 hash value of function code, which is used to determine whether the function has changed.
  version
    string    Function version, which is automatically generated by the system. The version name is in the format of "vYYYYMMDD-HHMMSS" (v+year/month/day-hour/minute/second).
  image_name
    string    Internal identifier of a function version.
  xrole
    string    Agency used by the function. You need to create an agency on the IAM console. This field is mandatory when a function needs to access other services.
  app_xrole
    string    Agency used by the function app. You need to create an agency on the IAM console. This field is mandatory when a function needs to access other services.
  description
    string    Function description.
  version_description
    string    Version description.
  last_modified
    string    Time when the function was last updated.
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
  depend_list.[N]
    array<string>    Dependency IDs.
  depend_version_list.[N]
    array<string>    Dependency version ID list.
  strategy_config.concurrency
    integer    Maximum number of instances for a single function. For v1, the value can be 0 or –1; for v2, it ranges from –1 to 1000.
  strategy_config.concurrent_num
    integer    Number of concurrent requests per instance. This parameter is supported only by v2. The value ranges from 1 to 1,000.
  extend_config
    string    Extended configuration.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code_filename": "index.zip",
  "code_size": 6709,
  "code_type": "zip",
  "cpu": 300,
  "digest": "faa825575c45437cddd4e369bea69893bcbe195d478178462ad90984fe72993f3f59d15f41c5373f807f3e05fb9af322c55dabeb16565c386e402413458e6068",
  "domain_id": "14ee2e35****a7998b******aa24cabf",
  "enterprise_project_id": "46b6f338fc3445b8846c71dfb1fbxxxx",
  "func_name": "test_v1_2",
  "func_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbd9e8:function:default:test_v1_2",
  "handler": "index.handler",
  "image_name": "latest-191025153727@zehht",
  "last_modified": "2019-10-25T15:37:27+08:00",
  "memory_size": 128,
  "namespace": "46b6f338fc3445b8846c71dfb1fbd9e8",
  "package": "default",
  "project_name": "{region}",
  "runtime": "Node.js6.10",
  "strategy_config": {
    "concurrency": -1
  },
  "timeout": 3,
  "version": "latest"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "FSS.1061",
  "error_msg": "The function has existed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
