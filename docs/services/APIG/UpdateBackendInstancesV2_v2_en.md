# UpdateBackendInstancesV2

This API is used to update the backend instances of a specified VPC channel. During the update, the request parameters overwrite the backend instances of the corresponding cloud server group. If no cloud server group is specified, all cloud server groups are overwritten.

Backend instances cannot be updated for a reference load balance channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/members`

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
  --member_group_name
    optional    string    body    Backend server group to be modified.
    
    If this parameter is not specified, all backends defined by members for the VPC channel are modified.
    
    If this parameter is specified, only the backend instances in the backend server group defined by members are modified. Input parameters of other backend server groups are ignored. For example, if member_group_name=primary is passed, only backend instances of backend server group 105c6902457144a4820dff8b1ad63331 in members are modified.
  --members.[N]
    optional    object    body    Backend instances.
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

Run `hcloud APIG UpdateBackendInstancesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateBackendInstancesV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "member_group_name": "value",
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
hcloud APIG UpdateBackendInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "create_time": "2020-07-23T09:13:24Z",
      "ecs_id": "192.168.2.25",
      "ecs_name": "192.168.2.25",
      "host": "192.168.2.25",
      "id": "683b6807cad54122a6777ad047a6178e",
      "is_backup": false,
      "member_group_id": "631b551cddda40478ef720163a9412ed",
      "member_group_name": "primary",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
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
