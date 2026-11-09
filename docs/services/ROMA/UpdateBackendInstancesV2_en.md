# UpdateBackendInstancesV2

Update the backend instance of a specified VPC channel. During the update, the transferred request parameters are used to overwrite the backend instances of the corresponding cloud service group. If you do not specify the modified cloud server group, perform full overwriting.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/members`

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
  --member_group_name
    optional    string    body    Backend server group to be modified.
    
     If this parameter is not passed, use the definition in members to fully overwrite the backend of the VPC channel.
    
     When this parameter is passed, only the backend instance of the corresponding backend server group in members are processed. Input parameters of other backend server groups are ignored. For example, if member_group_name is set to primary, only backend instances whose backend server group is 105c6902457144a4820dff8b1ad63331 in members are processed.
  --members.[N]
    optional    array<string>    body    Backend server list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateBackendInstancesV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateBackendInstancesV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "member_group_name": "string",
    "members": [
      {}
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
hcloud ROMA UpdateBackendInstancesV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  members.[N]
    array<string>    Cloud server list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "create_time": "2020-07-23T09:13:24Z",
      "host": "192.168.2.25",
      "id": "683b6807cad54122a6777ad047a6178e",
      "is_backup": false,
      "member_group_name": "primary",
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 1
    },
    {
      "create_time": "2020-07-02T09:13:24Z",
      "host": "192.168.1.1",
      "id": "6318cc7e625245338297305dc9b9b83b",
      "is_backup": false,
      "member_group_name": "backup",
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 10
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
