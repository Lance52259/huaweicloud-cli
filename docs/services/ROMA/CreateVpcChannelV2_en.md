# CreateVpcChannelV2

This API is used to create a VPC channel from ROMA Connect APIC to your private VPC resources. Afterwards, when creating an API, you can configure your backend service to use this VPC channel so that ROMA Connect APIC can directly access your private VPC resources.
 > You can create a maximum of 200 VPC channels. If you need to support more VPC channels, contact technical support to adjust the quota.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --balance_strategy
    required    integer    body    Distribution algorithm.
     - 1: WRR
     - 2: WLC
     - 3: SH
     - 4: URI hashing
  --member_type
    required    string    body    Member type of the VPC channel. In the site scenario, select ip.
     - ip
     - ecs
  --name
    required    string    body    VPC channel name.
    
     The value is a string of 3 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. The value must start with an English letter.
     > Characters must be encoded using UTF-8 or Unicode.
  --port
    required    integer    body    Port number of the host in the VPC channel.
    
     The value ranges from 1 to 65535.
  --dict_code
    optional    string    body    The dictionary code of a VPC channel.
    
     The value can contain letters, digits, and special characters (-_).
    
     Not supported currently.
  --member_groups.[N].dict_code
    optional    string    body    Dictionary code of the backend server group of the VPC channel.
    
     The code can contain letters, digits, and special characters (-_).
    
     Not supported currently.
  --member_groups.[N].member_group_name
    optional    string    body    Name of the backend server group of the VPC channel.
  --member_groups.[N].member_group_remark
    optional    string    body    Description of the backend server group of the VPC channel.
  --member_groups.[N].member_group_weight
    optional    integer    body    Weight of the backend server group of the VPC channel.
    
     If servers exist in the current server group and the weight value exists, the weight value is automatically used to assign weights.
  --members.[N]
    optional    array<string>    body    Backend server list.
  --vpc_health_config.enable_client_ssl
    optional    boolean    body    Whether to enable two-way authentication. If this function is enabled, the certificate specified by backend_client_certificate in the instance configuration is used.
  --vpc_health_config.http_code
    optional    string    body    Response codes for determining a successful HTTP response. The value can be any integer within 100–599 in one of the following formats:
     Multiple values, for example, 200,201,202
     Range, for example, 200-299
     Multiple values and ranges, for example, 201,202,210-299.
     This parameter is required if protocol is set to http.
  --vpc_health_config.method
    optional    string    body    Request method for health checks.
  --vpc_health_config.path
    optional    string    body    Destination path for health checks. This parameter is required if protocol is set to http.
  --vpc_health_config.port
    optional    integer    body    Destination port for health checks. If this parameter is not specified or set to 0, the host port of the VPC channel is used.
    
     If the port has a non-zero value, the port is used for health checks.
  --vpc_health_config.protocol
    optional    string    body    Protocol for performing health checks on backend servers in the VPC channel
  --vpc_health_config.status
    optional    integer    body    Health check status
     - 1: available
     - 2: unavailable
  --vpc_health_config.threshold_abnormal
    optional    integer    body    Unhealthy threshold, which refers to the number of consecutive failed checks required for a backend server to be considered unhealthy.
  --vpc_health_config.threshold_normal
    optional    integer    body    Healthy threshold, which refers to the number of consecutive successful checks required for a backend server to be considered healthy.
  --vpc_health_config.time_interval
    optional    integer    body    Interval between consecutive checks. Unit: s. The value must be greater than that of timeout.
  --vpc_health_config.timeout
    optional    integer    body    Timeout for determining whether a health check fails. Unit: s. The value must be less than that of time_interval.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateVpcChannelV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateVpcChannelV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "balance_strategy": 1,
    "dict_code": "string",
    "member_groups": [
      {
        "dict_code": "string",
        "member_group_name": "string",
        "member_group_remark": "string",
        "member_group_weight": 0
      }
    ],
    "member_type": "ip",
    "members": [
      {}
    ],
    "name": "string",
    "port": 0,
    "vpc_health_config": {
      "enable_client_ssl": true,
      "http_code": "string",
      "method": "GET",
      "path": "string",
      "port": 0,
      "protocol": "TCP",
      "status": 1,
      "threshold_abnormal": 0,
      "threshold_normal": 0,
      "time_interval": 0,
      "timeout": 0
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateVpcChannelV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  balance_strategy
    integer    Distribution algorithm.
     - 1: WRR
     - 2: WLC
     - 3: SH
     - 4: URI hashing
  dict_code
    string    The dictionary code of a VPC channel.
    
     The value can contain letters, digits, and special characters (-_).
    
     Not supported currently.
  member_type
    string    Member type of the VPC channel. In the site scenario, select ip.
     - ip
     - ecs
  name
    string    VPC channel name.
    
     The value is a string of 3 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. The value must start with an English letter.
     > Characters must be encoded using UTF-8 or Unicode.
  port
    integer    Port number of the host in the VPC channel.
    
     The value ranges from 1 to 65535.
  create_time
    string    Time when the VPC channel is created.
  id
    string    VPC channel ID.
  member_groups.[N]
    array<string>    List of backend cloud server groups.
    
     [Not supported currently.](tag:Site)
  status
    integer    VPC channel status.
     - 1: normal
     - 2: abnormal
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "balance_strategy": 1,
  "create_time": "2020-07-23T07:11:57.244829604Z",
  "id": "105c6902457144a4820dff8b1ad63331",
  "member_type": "ip",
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620e"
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
