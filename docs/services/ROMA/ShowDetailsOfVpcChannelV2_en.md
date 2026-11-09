# ShowDetailsOfVpcChannelV2

This API is used to query the details of a VPC channel.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --vpc_channel_id
    required    string    path    VPC channel ID.
```

## Examples

```bash
hcloud ROMA ShowDetailsOfVpcChannelV2 --cli-profile=profileName --project_id=value --instance_id=value --vpc_channel_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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
  members.[N]
    array<string>    Backend server list.
  vpc_health_config.enable_client_ssl
    boolean    Whether to enable two-way authentication. If this function is enabled, the certificate specified by backend_client_certificate in the instance configuration is used.
  vpc_health_config.http_code
    string    Response codes for determining a successful HTTP response. The value can be any integer within 100–599 in one of the following formats:
     Multiple values, for example, 200,201,202
     Range, for example, 200-299
     Multiple values and ranges, for example, 201,202,210-299.
     This parameter is required if protocol is set to http.
  vpc_health_config.method
    string    Request method for health checks.
  vpc_health_config.path
    string    Destination path for health checks. This parameter is required if protocol is set to http.
  vpc_health_config.port
    integer    Destination port for health checks. If this parameter is not specified or set to 0, the host port of the VPC channel is used.
    
     If the port has a non-zero value, the port is used for health checks.
  vpc_health_config.protocol
    string    Protocol for performing health checks on backend servers in the VPC channel
  vpc_health_config.status
    integer    Health check status
     - 1: available
     - 2: unavailable
  vpc_health_config.threshold_abnormal
    integer    Unhealthy threshold, which refers to the number of consecutive failed checks required for a backend server to be considered unhealthy.
  vpc_health_config.threshold_normal
    integer    Healthy threshold, which refers to the number of consecutive successful checks required for a backend server to be considered healthy.
  vpc_health_config.time_interval
    integer    Interval between consecutive checks. Unit: s. The value must be greater than that of timeout.
  vpc_health_config.timeout
    integer    Timeout for determining whether a health check fails. Unit: s. The value must be less than that of time_interval.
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
  "id": "56a7d7358e1b42459c9d730d65b14e59",
  "member_type": "ip",
  "members": [
    {
      "create_time": "2020-07-23T07:11:57Z",
      "host": "192.168.0.5",
      "id": "be63c6260a1043888187f84af39c9f0e",
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 1
    },
    {
      "create_time": "2020-07-23T07:11:57Z",
      "host": "192.168.1.124",
      "id": "a57b13f1b89b417ca8acd76909e6df67",
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 2
    }
  ],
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
    "threshold_abnormal": 5,
    "threshold_normal": 2,
    "time_interval": 10,
    "timeout": 5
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
