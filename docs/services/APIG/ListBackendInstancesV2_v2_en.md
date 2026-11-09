# ListBackendInstancesV2

This API is used to query the backend instances of a specified VPC channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/members`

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
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --member_group_id
    optional    string    query    Backend server group ID.
  --member_group_name
    optional    string    query    Backend server group name.
  --name
    optional    string    query    Cloud server name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. Separate multiple parameter names with commas (,).
    
    Currently, name and member_group_name are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListBackendInstancesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListBackendInstancesV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vpc_channel_id": "value"
  },
  "query": {
    "limit": 1,
    "member_group_id": "value",
    "member_group_name": "value",
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListBackendInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
      "create_time": "2020-07-23T07:11:57Z",
      "ecs_id": "192.168.0.5",
      "ecs_name": "192.168.0.5",
      "health_status": "unhealthy",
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
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
