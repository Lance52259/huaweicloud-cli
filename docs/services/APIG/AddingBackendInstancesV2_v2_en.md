# AddingBackendInstancesV2

This API is used to add backend instances to a VPC channel.

If a backend instance with the specified address already exists, the instance information is updated. If the request body contains multiple backend instance definitions with the same address, the first definition is used.

Backend instances cannot be added or updated for a reference load balance channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/members`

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
  --members.[N]
    required    object    body    Backend instances.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG AddingBackendInstancesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG AddingBackendInstancesV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    ]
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
hcloud APIG AddingBackendInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "members": [
    {
      "create_time": "2020-07-23T09:13:24Z",
      "ecs_id": "3082720c-3c15-409c-9ae3-4983ddfb6a9d",
      "ecs_name": "APIGtest",
      "host": "192.168.2.25",
      "id": "683b6807cad54122a6777ad047a6178e",
      "is_backup": false,
      "member_group_id": "cf868f0224084710a1e188b7d3057c52",
      "member_group_name": "test",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "105c6902457144a4820dff8b1ad63331",
      "weight": 1
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2004",
  "error_msg": "The parameter value is outside the allowable range,parameterName:weight. Please refer to the support documentation"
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
