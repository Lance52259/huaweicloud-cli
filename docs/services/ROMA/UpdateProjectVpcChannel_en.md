# UpdateProjectVpcChannel

In a project, VPC channels of multiple instances are modified in batches based on the VPC channel name. If the VPC channel does not exist in the instance, create the channel. Note: This parameter is available only when vpc_name_modifiable is set to off.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apic/vpc-channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --balance_strategy
    required    integer    body    Distribution algorithm.
     - 1: WRR
     - 2: WLC
     - 3: SH
     - 4: URI hashing
  --instance_ids.[N]
    required    array<string>    body    List of associated instances. The value must contain at least one instance ID and a maximum of 10 instance IDs. To increase the quota, contact technical support to modify the PROJECT_VPC_OPERATOR_NUM_LIMIT configuration.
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

Run `hcloud ROMA UpdateProjectVpcChannel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateProjectVpcChannel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "balance_strategy": 1,
    "dict_code": "string",
    "instance_ids": [
      {}
    ],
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
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateProjectVpcChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_vpc_channels.[N]
    array<string>    List of project VPC channels.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project_vpc_channels": [
    {
      "balance_strategy": 1,
      "instance_id": "eea73cde015940908ae0117d67bf7330",
      "instance_name": "test1",
      "member_groups": [
        {
          "create_time": "2021-08-30T14:02:25Z",
          "member_group_id": "ec79066c6f6f462e91ff3f17f0e43f2a",
          "member_group_name": "test",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-30T14:02:25Z"
        },
        {
          "create_time": "2021-08-04T06:03:47Z",
          "member_group_id": "5b26a82cd18547f3ada54b3cfa641df9",
          "member_group_name": "default",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-04T06:03:47Z"
        }
      ],
      "member_type": "ip",
      "name": "VPC_demo",
      "port": 22,
      "type": 2,
      "vpc_health_config": {
        "enable_client_ssl": false,
        "http_code": "200",
        "path": "/vpc/demo",
        "port": 22,
        "protocol": "http",
        "threshold_abnormal": 5,
        "threshold_normal": 2,
        "time_interval": 10,
        "timeout": 5
      }
    },
    {
      "balance_strategy": 1,
      "instance_id": "ddd73cde017890908ae0117d67bf7330",
      "instance_name": "test2",
      "member_groups": [
        {
          "create_time": "2021-08-30T14:02:25Z",
          "member_group_id": "ec79066c6f6f462e91ff3f17f0e43f2a",
          "member_group_name": "test",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-30T14:02:25Z"
        },
        {
          "create_time": "2021-08-04T06:03:47Z",
          "member_group_id": "5b26a82cd18547f3ada54b3cfa641df9",
          "member_group_name": "default",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-04T06:03:47Z"
        }
      ],
      "member_type": "ip",
      "name": "VPC_demo",
      "port": 22,
      "type": 2,
      "vpc_health_config": {
        "enable_client_ssl": false,
        "http_code": "200",
        "path": "/vpc/demo",
        "port": 22,
        "protocol": "http",
        "threshold_abnormal": 5,
        "threshold_normal": 2,
        "time_interval": 10,
        "timeout": 5
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "The request parameters must be specified,parameterName:name. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
