# UpdateVpcChannelV2

This API is used to update parameters of a specified VPC channel.

If the VPC channel is overwritten with an empty backend instance list, all the existing backend instances will be deleted.

If the VPC channel is overwritten with an empty backend server group list, all the existing backend server groups will be deleted.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --vpc_channel_id
    required    string    path    VPC channel ID.
  --VpcCreate
    required    object    body    -
  --balance_strategy
    required    integer    body    Distribution algorithm.
    - 1: Weighted round robin (WRR).
    - 2: Weighted least connections (WLC).
    - 3: Source hashing.
    - 4: URI hashing.
  --member_type
    required    string    body    Member type of the VPC channel.
    - ip
    - ecs
  --name
    required    string    body    VPC channel name.
    
    
    
    It can contain 3 to 64 characters, starting with a letter. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  --port
    required    integer    body    Host port of the VPC channel.
    
    Range: 1–65535.
  --dict_code
    optional    string    body    Dictionary code of the VPC channel.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    This parameter is currently not supported.
  --member_groups.[N].dict_code
    optional    string    body    Dictionary code of the backend server group.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    Currently, this parameter is not supported.
  --member_groups.[N].member_group_name
    optional    string    body    Name of the VPC channel's backend server group. It can contain 3 to 64 characters, starting with a letter. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --member_groups.[N].member_group_remark
    optional    string    body    Description of the backend server group.
  --member_groups.[N].member_group_weight
    optional    integer    body    Weight of the backend server group.
    
    If the server group contains servers and a weight has been set for it, the weight is automatically used to assign weights to servers in this group.
  --member_groups.[N].microservice_labels.[N].label_name
    optional    string    body    Tag name.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  --member_groups.[N].microservice_labels.[N].label_value
    optional    string    body    Tag value.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  --member_groups.[N].microservice_port
    optional    integer    body    Port of the backend server group. This parameter is supported only when the VPC channel type is microservice. If the port number is 0, all addresses in the backend server group use the original load balancing port to inherit logic.
  --member_groups.[N].microservice_version
    optional    string    body    Version of the backend server group. This parameter is supported only when the VPC channel type is microservice.
  --member_groups.[N].reference_vpc_channel_id
    optional    string    body    ID of the reference load balance channel. This parameter is supported only when the VPC channel type is reference (vpc_channel_type=reference).
  --members.[N]
    optional    object    body    Backend instances of the VPC channel.
    
    This field will not be used to add or update backend instances for a reference load balance channel.
  --members.[N].ecs_id
    optional    string    body    Backend server ID.
    
    This parameter is required if the backend instance type is ecs. The value can contain 1 to 64 characters, including letters, digits, hyphens (-), and underscores (_).
  --members.[N].ecs_name
    optional    string    body    Backend server name.
    
    This parameter is required if the backend instance type is ecs. The value can contain 1 to 64 characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --members.[N].host
    optional    string    body    Backend server address.
    
    This parameter is required when the member type is IP address.
  --members.[N].is_backup
    optional    boolean    body    Indicates whether the backend service is a standby node. 
    
    After you enable this option, the corresponding backend service serves as the standby node and works only when all non-standby nodes are faulty. 
    
    This function is supported only when your gateway has been upgraded to the corresponding version. If your gateway does not support this function, contact technical support.
  --members.[N].member_group_name
    optional    string    body    Backend server group name. The server group facilitates backend service address modification.
  --members.[N].port
    optional    integer    body    Backend server port.
  --members.[N].status
    optional    integer    body    Backend server status.
      - 1: available
      - 2: unavailable
  --members.[N].weight
    optional    integer    body    Weight.
    
    The higher the weight is, the more requests a backend service will receive.
  --microservice_info.cce_info.app_name
    optional    string    body    App name. Start with a letter, and include only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  --microservice_info.cce_info.cluster_id
    optional    string    body    CCE cluster ID.
  --microservice_info.cce_info.label_key
    optional    string    body    Service label key. Start with a letter or digit, and use only letters, digits, and these special characters: -_./:(). (1 to 64 characters)
  --microservice_info.cce_info.label_value
    optional    string    body    Service label value. Start with a letter, and include only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  --microservice_info.cce_info.namespace
    optional    string    body    Namespace.
  --microservice_info.cce_info.workload_type
    optional    string    body    Workload type.
    - deployment
    - statefulset
    - daemonset
  --microservice_info.cce_service_info.cluster_id
    optional    string    body    CCE cluster ID.
  --microservice_info.cce_service_info.namespace
    optional    string    body    Namespace. 1 to 63 characters. Use lowercase letters, digits, and hyphens (-). Start with a letter and end with a letter or digit.
  --microservice_info.cce_service_info.service_name
    optional    string    body    Service name. Start with a letter, and use only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  --microservice_info.cse_info.engine_id
    optional    string    body    Microservice engine ID.
  --microservice_info.cse_info.service_id
    optional    string    body    Microservice ID.
  --microservice_info.nacos_info.cluster_name
    optional    string    body    Cluster name. The default value is **DEFAULT**. Only letters, numbers, hyphens (-), underscores (_) are allowed. Max.: 64 characters
  --microservice_info.nacos_info.group_name
    optional    string    body    Group name. The default value is **DEFAULT_GROUP**. Only letters, numbers, hyphens (-), underscores (_), periods (.), and colons (:) are allowed. Max.: 128 characters
  --microservice_info.nacos_info.namespace
    optional    string    body    Namespace ID. If the default namespace **public** is used, leave this parameter empty. Only letters, numbers, hyphens (-), underscores (_) are allowed. Max.: 64 characters
  --microservice_info.nacos_info.server_config.[N].grpc_port
    optional    integer    body    gRPC port number of the Nacos server. Default: port number + 1000 Range: 1–65535.
  --microservice_info.nacos_info.server_config.[N].ip_address
    optional    string    body    IP address of the Nacos server.
  --microservice_info.nacos_info.server_config.[N].port
    optional    integer    body    Port number of the Nacos server. Range: 1–65535.
  --microservice_info.nacos_info.service_name
    optional    string    body    Microservice name. The value cannot start with @ or contain @@. Max.: 512 characters
  --microservice_info.nacos_info.user_info.password
    optional    string    body    Nacos password.
  --microservice_info.nacos_info.user_info.user_name
    optional    string    body    Nacos username.
  --microservice_info.service_type
    optional    string    body    Microservice type.
    - CSE: CSE microservice registration center
    - CCE: CCE workload
    - CCE_SERVICE: CCE service (not supported)
    - NACOS: Nacos registration center. **nacos_info** is mandatory.
  --type
    optional    integer    body    VPC channel type. The default type is server.
    - 2: Server type
    - 3: Microservice type
    
    If **vpc_channel_type** is empty, the load balance channel type is determined by the **type** field.
    If the value of **type** is not **3** or the value of **microservice_info** is empty, the VPC channel type is server by default.
    If the value of **type** is **3** and the value of **microservice_info** is not empty, the VPC channel type is microservice.
    
    When you modify a load balance channel, the VPC channel type will remain unchanged.
    
    Use the vpc_channel_type field to specify the load balance channel type.
  --vpc_channel_type
    optional    string    body    VPC channel type.
    - builtin: server type
    - microservice: microservice type
    - reference: reference load balance channel
    
    If vpc_channel_type is empty, the load balance channel type depends on the value of the type field.
    If vpc_channel_type is non-empty and type is non-empty or non-zero, an error occurs when they are specified.
    If vpc_channel_type is non-empty and type is empty or 0, the value of vpc_channel_type is used to specify the load balance channel type.
    
    When you modify a load balance channel, the channel type will remain unchanged.
  --vpc_health_config
    optional    object    body    -
  --vpc_health_config.enable_client_ssl
    optional    boolean    body    Indicates whether to enable two-way authentication. If this function is enabled, the certificate specified in the backend_client_certificate configuration item of the instance is used.
  --vpc_health_config.http_code
    optional    string    body    Response codes for determining a successful HTTP response. The value can be any integer within 100–599 in one of the following formats:
    - Multiple values, for example, 200,201,202
    - Range, for example, 200-299
    - Multiple values and ranges, for example, 201,202,210-299.
    This parameter is required if protocol is set to http.
  --vpc_health_config.method
    optional    string    body    Request method for health checks.
  --vpc_health_config.path
    optional    string    body    Destination path for health checks. This parameter is required if protocol is set to http or https.
  --vpc_health_config.port
    optional    integer    body    Destination port for health checks. If this parameter is not specified or set to 0, the host port of the VPC channel is used. 
    
    If this parameter is set to a non-zero value, the corresponding port is used for health checks.
  --vpc_health_config.protocol
    optional    string    body    Protocol for performing health checks on backend servers in the VPC channel.
    - TCP
    - HTTP
    - HTTPS
  --vpc_health_config.status
    optional    integer    body    Health check result.
      - 1: available
      - 2: unavailable
  --vpc_health_config.threshold_abnormal
    optional    integer    body    Unhealthy threshold, which refers to the number of consecutive failed checks required for a backend server to be considered unhealthy.
  --vpc_health_config.threshold_normal
    optional    integer    body    Healthy threshold. It refers to the number of consecutive successful checks required for a backend server to be considered healthy.
  --vpc_health_config.time_interval
    optional    integer    body    Interval between consecutive checks. Unit: s. The value must be greater than the value of timeout.
  --vpc_health_config.timeout
    optional    integer    body    Timeout for determining whether a health check fails. Unit: s. The value must be less than the value of time_interval.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateVpcChannelV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateVpcChannelV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "VpcCreate": "value",
    "balance_strategy": 1,
    "dict_code": "value",
    "member_groups": [
      {
        "dict_code": "value",
        "member_group_name": "value",
        "member_group_remark": "value",
        "member_group_weight": 1,
        "microservice_labels": [
          {
            "label_name": "value",
            "label_value": "value"
          }
        ],
        "microservice_port": 1,
        "microservice_version": "value",
        "reference_vpc_channel_id": "value"
      }
    ],
    "member_type": "value",
    "members": [
      {
        "ecs_id": "value",
        "ecs_name": "value",
        "host": "value",
        "is_backup": true,
        "member_group_name": "value",
        "port": 1,
        "status": 1,
        "weight": 1
      }
    ],
    "microservice_info": {
      "cce_info": {
        "app_name": "value",
        "cluster_id": "value",
        "label_key": "value",
        "label_value": "value",
        "namespace": "value",
        "workload_type": "value"
      },
      "cce_service_info": {
        "cluster_id": "value",
        "namespace": "value",
        "service_name": "value"
      },
      "cse_info": {
        "engine_id": "value",
        "service_id": "value"
      },
      "nacos_info": {
        "cluster_name": "value",
        "group_name": "value",
        "namespace": "value",
        "server_config": [
          {
            "grpc_port": 1,
            "ip_address": "value",
            "port": 1
          }
        ],
        "service_name": "value",
        "user_info": {
          "password": "value",
          "user_name": "value"
        }
      },
      "service_type": "value"
    },
    "name": "value",
    "port": 1,
    "type": 1,
    "vpc_channel_type": "value",
    "vpc_health_config": {
      "enable_client_ssl": true,
      "http_code": "value",
      "method": "value",
      "path": "value",
      "port": 1,
      "protocol": "value",
      "status": 1,
      "threshold_abnormal": 1,
      "threshold_normal": 1,
      "time_interval": 1,
      "timeout": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vpc_channel_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateVpcChannelV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "balance_strategy": 2,
  "create_time": "2020-07-23T07:11:57Z",
  "dict_code": "",
  "id": "18174f5f4f1a4dc29f33aeadd9788e5f",
  "member_groups": [
    {
      "create_time": "2020-07-23T07:11:57.244829604Z",
      "member_group_id": "c1ce135c705c4066853a0460b318fe16",
      "member_group_name": "test",
      "member_group_remark": "remark",
      "member_group_weight": 1,
      "update_time": "2020-07-23T07:11:57.244829604Z"
    },
    {
      "create_time": "2020-07-23T07:11:57.244829604Z",
      "member_group_id": "c1ce135c705c4066853a0460b318fe17",
      "member_group_name": "default",
      "member_group_remark": "remark",
      "member_group_weight": 2,
      "update_time": "2020-07-23T07:11:57.244829604Z"
    }
  ],
  "member_type": "ip",
  "microservice_info": {
    "cce_info": {
      "app_name": "",
      "cluster_id": "",
      "cluster_name": "",
      "namespace": "",
      "workload_type": ""
    },
    "create_time": "",
    "cse_info": {
      "cse_app_id": "",
      "engine_id": "",
      "engine_name": "",
      "register_address": "",
      "service_id": "",
      "service_name": ""
    },
    "id": "",
    "instance_id": "",
    "service_type": "",
    "update_time": ""
  },
  "name": "VPC_demo",
  "port": 22,
  "status": 1,
  "type": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified, parameter name:members"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3023",
  "error_msg": "The VPC channel does not exist,id:56a7d7358e1b42459c9d730d65b14e59"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
