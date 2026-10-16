# ShowDetailsOfVpcChannelV2

This API is used to query the details of a VPC channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
