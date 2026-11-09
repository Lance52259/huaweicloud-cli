# UpdateHealthCheck

Modify VPC channel health checks.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/health-config`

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
  --protocol
    required    string    body    Protocol for performing health checks on backend servers in the VPC channel
  --threshold_abnormal
    required    integer    body    Unhealthy threshold, which refers to the number of consecutive failed checks required for a backend server to be considered unhealthy.
  --threshold_normal
    required    integer    body    Healthy threshold, which refers to the number of consecutive successful checks required for a backend server to be considered healthy.
  --time_interval
    required    integer    body    Interval between consecutive checks. Unit: s. The value must be greater than that of timeout.
  --enable_client_ssl
    optional    boolean    body    Whether to enable two-way authentication. If this function is enabled, the certificate specified by backend_client_certificate in the instance configuration is used.
  --http_code
    optional    string    body    Response codes for determining a successful HTTP response. The value can be any integer within 100–599 in one of the following formats:
     Multiple values, for example, 200,201,202
     Range, for example, 200-299
     Multiple values and ranges, for example, 201,202,210-299.
     This parameter is required if protocol is set to http.
  --method
    optional    string    body    Request method for health checks.
  --path
    optional    string    body    Destination path for health checks. This parameter is required if protocol is set to http.
  --port
    optional    integer    body    Destination port for health checks. If this parameter is not specified or set to 0, the host port of the VPC channel is used.
    
     If the port has a non-zero value, the port is used for health checks.
  --status
    optional    integer    body    Health check status
     - 1: available
     - 2: unavailable
  --timeout
    optional    integer    body    Timeout for determining whether a health check fails. Unit: s. The value must be less than that of time_interval.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateHealthCheck --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateHealthCheck --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
hcloud ROMA UpdateHealthCheck --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enable_client_ssl
    boolean    Whether to enable two-way authentication. If this function is enabled, the certificate specified by backend_client_certificate in the instance configuration is used.
  http_code
    string    Response codes for determining a successful HTTP response. The value can be any integer within 100–599 in one of the following formats:
     Multiple values, for example, 200,201,202
     Range, for example, 200-299
     Multiple values and ranges, for example, 201,202,210-299.
     This parameter is required if protocol is set to http.
  method
    string    Request method for health checks.
  path
    string    Destination path for health checks. This parameter is required if protocol is set to http.
  port
    integer    Destination port for health checks. If this parameter is not specified or set to 0, the host port of the VPC channel is used.
    
     If the port has a non-zero value, the port is used for health checks.
  protocol
    string    Protocol for performing health checks on backend servers in the VPC channel
  status
    integer    Health check status
     - 1: available
     - 2: unavailable
  threshold_abnormal
    integer    Unhealthy threshold, which refers to the number of consecutive failed checks required for a backend server to be considered unhealthy.
  threshold_normal
    integer    Healthy threshold, which refers to the number of consecutive successful checks required for a backend server to be considered healthy.
  time_interval
    integer    Interval between consecutive checks. Unit: s. The value must be greater than that of timeout.
  timeout
    integer    Timeout for determining whether a health check fails. Unit: s. The value must be less than that of time_interval.
  create_time
    string    Creation time.
  id
    string    Health check ID.
  vpc_channel_id
    string    VPC channel ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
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
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
