# ShowDetailsOfVpcChannelV2

This API is used to query the details of a VPC channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}`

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
```

## Examples

```bash
hcloud APIG ShowDetailsOfVpcChannelV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --vpc_channel_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  balance_strategy
    integer    Distribution algorithm.
    - 1: Weighted round robin (WRR).
    - 2: Weighted least connections (WLC).
    - 3: Source hashing.
    - 4: URI hashing.
  dict_code
    string    Dictionary code of the VPC channel.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    This parameter is currently not supported.
  member_type
    string    Member type of the VPC channel.
    - ip
    - ecs
  name
    string    VPC channel name.
    
    
    
    It can contain 3 to 64 characters, starting with a letter. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  port
    integer    Host port of the VPC channel.
    
    Range: 1–65535.
  type
    integer    VPC channel type. The default type is server.
    - 2: Server type
    - 3: Microservice type
    
    If **vpc_channel_type** is empty, the load balance channel type is determined by the **type** field.
    If the value of **type** is not **3** or the value of **microservice_info** is empty, the VPC channel type is server by default.
    If the value of **type** is **3** and the value of **microservice_info** is not empty, the VPC channel type is microservice.
    
    When you modify a load balance channel, the VPC channel type will remain unchanged.
    
    Use the vpc_channel_type field to specify the load balance channel type.
  vpc_channel_type
    string    VPC channel type.
    - builtin: server type
    - microservice: microservice type
    - reference: reference load balance channel
    
    If vpc_channel_type is empty, the load balance channel type depends on the value of the type field.
    If vpc_channel_type is non-empty and type is non-empty or non-zero, an error occurs when they are specified.
    If vpc_channel_type is non-empty and type is empty or 0, the value of vpc_channel_type is used to specify the load balance channel type.
    
    When you modify a load balance channel, the channel type will remain unchanged.
  create_time
    string    Time when the VPC channel is created.
  id
    string    VPC channel ID.
  member_groups.[N]
    array<string>    Backend server groups.
  microservice_info.cce_info.app_name
    string    App name. Start with a letter, and include only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  microservice_info.cce_info.cluster_id
    string    CCE cluster ID.
  microservice_info.cce_info.label_key
    string    Service label key. Start with a letter or digit, and use only letters, digits, and these special characters: -_./:(). (1 to 64 characters)
  microservice_info.cce_info.label_value
    string    Service label value. Start with a letter, and include only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  microservice_info.cce_info.namespace
    string    Namespace.
  microservice_info.cce_info.workload_type
    string    Workload type.
    - deployment
    - statefulset
    - daemonset
  microservice_info.cce_info.cluster_name
    string    CCE cluster name.
  microservice_info.cce_service_info.cluster_id
    string    CCE cluster ID.
  microservice_info.cce_service_info.namespace
    string    Namespace. 1 to 63 characters. Use lowercase letters, digits, and hyphens (-). Start with a letter and end with a letter or digit.
  microservice_info.cce_service_info.service_name
    string    Service name. Start with a letter, and use only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  microservice_info.cce_service_info.cluster_name
    string    CCE cluster name.
  microservice_info.create_time
    string    Microservice creation time.
  microservice_info.cse_info.engine_id
    string    Microservice engine ID.
  microservice_info.cse_info.service_id
    string    Microservice ID.
  microservice_info.cse_info.cse_app_id
    string    App to which the microservice belongs.
  microservice_info.cse_info.engine_name
    string    Microservice engine name.
  microservice_info.cse_info.register_address
    string    Registration center address.
  microservice_info.cse_info.service_name
    string    Microservice name.
  microservice_info.cse_info.version
    string    Microservice version, which has been discarded and is reflected in the version of the backend server group.
  microservice_info.id
    string    Microservice ID.
  microservice_info.instance_id
    string    Gateway ID.
  microservice_info.nacos_info.cluster_name
    string    Cluster name. The default value is **DEFAULT**. Only letters, numbers, hyphens (-), underscores (_) are allowed. Max.: 64 characters
  microservice_info.nacos_info.group_name
    string    Group name. The default value is **DEFAULT_GROUP**. Only letters, numbers, hyphens (-), underscores (_), periods (.), and colons (:) are allowed. Max.: 128 characters
  microservice_info.nacos_info.namespace
    string    Namespace ID. If the default namespace **public** is used, leave this parameter empty. Only letters, numbers, hyphens (-), underscores (_) are allowed. Max.: 64 characters
  microservice_info.nacos_info.server_config.[N].grpc_port
    integer    gRPC port number of the Nacos server. Default: port number + 1000 Range: 1–65535.
  microservice_info.nacos_info.server_config.[N].ip_address
    string    IP address of the Nacos server.
  microservice_info.nacos_info.server_config.[N].port
    integer    Port number of the Nacos server. Range: 1–65535.
  microservice_info.nacos_info.service_name
    string    Microservice name. The value cannot start with @ or contain @@. Max.: 512 characters
  microservice_info.nacos_info.user_info.password
    string    Nacos password.
  microservice_info.nacos_info.user_info.user_name
    string    Nacos username.
  microservice_info.service_type
    string    Microservice type.
    - CSE: CSE microservice registration center
    - CCE: CCE workload
    - CCE_SERVICE: CCE service (not supported).
    - NACOS: Nacos engine. **nacos_info** is mandatory.
  microservice_info.update_time
    string    Microservice update time.
  status
    integer    VPC channel status.
    - 1: normal
    - 2: abnormal
  members.[N]
    array<string>    Backend instances.
  vpc_health_config.enable_client_ssl
    boolean    Indicates whether to enable two-way authentication. If this function is enabled, the certificate specified in the backend_client_certificate configuration item of the instance is used.
  vpc_health_config.http_code
    string    Response codes for determining a successful HTTP response. The value can be any integer within 100–599 in one of the following formats:
    - Multiple values, for example, 200,201,202
    - Range, for example, 200-299
    - Multiple values and ranges, for example, 201,202,210-299.
    This parameter is required if protocol is set to http.
  vpc_health_config.method
    string    Request method for health checks.
  vpc_health_config.path
    string    Destination path for health checks. This parameter is required if protocol is set to http or https.
  vpc_health_config.port
    integer    Destination port for health checks. If this parameter is not specified or set to 0, the host port of the VPC channel is used. 
    
    If this parameter is set to a non-zero value, the corresponding port is used for health checks.
  vpc_health_config.protocol
    string    Protocol for performing health checks on backend servers in the VPC channel.
    - TCP
    - HTTP
    - HTTPS
  vpc_health_config.status
    integer    Health check result.
      - 1: available
      - 2: unavailable
  vpc_health_config.threshold_abnormal
    integer    Unhealthy threshold, which refers to the number of consecutive failed checks required for a backend server to be considered unhealthy.
  vpc_health_config.threshold_normal
    integer    Healthy threshold. It refers to the number of consecutive successful checks required for a backend server to be considered healthy.
  vpc_health_config.time_interval
    integer    Interval between consecutive checks. Unit: s. The value must be greater than the value of timeout.
  vpc_health_config.timeout
    integer    Timeout for determining whether a health check fails. Unit: s. The value must be less than the value of time_interval.
  vpc_health_config.create_time
    string    Creation time.
  vpc_health_config.id
    string    Health check ID.
  vpc_health_config.vpc_channel_id
    string    VPC channel ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "balance_strategy": 1,
  "create_time": "2020-07-23T07:11:57.244829604Z",
  "dict_code": "",
  "id": "56a7d7358e1b42459c9d730d65b14e59",
  "member_groups": [],
  "member_type": "ip",
  "members": [
    {
      "create_time": "2020-07-23T07:11:57Z",
      "ecs_id": "192.168.0.5",
      "ecs_name": "192.168.0.5",
      "health_status": "healthy",
      "host": "192.168.0.5",
      "id": "be63c6260a1043888187f84af39c9f0e",
      "is_backup": false,
      "member_group_id": "",
      "member_group_name": "",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 1
    },
    {
      "create_time": "2020-07-23T07:11:57Z",
      "ecs_id": "192.168.1.124",
      "ecs_name": "192.168.1.124",
      "health_status": "unhealthy",
      "host": "192.168.1.124",
      "id": "a57b13f1b89b417ca8acd76909e6df67",
      "is_backup": false,
      "member_group_id": "",
      "member_group_name": "",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 2
    }
  ],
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
  "type": 2,
  "vpc_health_config": {
    "create_time": "2020-07-23T07:11:57Z",
    "enable_client_ssl": false,
    "http_code": "200",
    "id": "3b3d02026c5f402d85e8645ea95b0816",
    "method": "GET",
    "path": "/vpc/demo",
    "port": 22,
    "protocol": "http",
    "status": 1,
    "threshold_abnormal": 5,
    "threshold_normal": 2,
    "time_interval": 10,
    "timeout": 5,
    "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:id. Please refer to the support documentation"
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
