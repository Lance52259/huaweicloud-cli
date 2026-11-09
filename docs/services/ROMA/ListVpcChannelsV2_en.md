# ListVpcChannelsV2

This API is used to query the VPC channels.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --dict_code
    optional    string    query    The dictionary code of a VPC channel.
    
     The value can contain letters, digits, and special characters (-_).
    
     Not supported currently.
  --id
    optional    string    query    VPC channel ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --member_group_id
    optional    string    query    ID of the backend server group.
  --member_group_name
    optional    string    query    Name of the backend server group.
  --member_host
    optional    string    query    Backend server address. By default, exact query is supported and fuzzy query is not supported.]
  --member_port
    optional    integer    query    Backend server port.
  --name
    optional    string    query    VPC channel name.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. If multiple parameters need to support exact match, separate them with commas (,).
    
     Currently, name and member_group_name are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListVpcChannelsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListVpcChannelsV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dict_code": "value",
    "id": "value",
    "limit": 1,
    "member_group_id": "value",
    "member_group_name": "value",
    "member_host": "value",
    "member_port": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListVpcChannelsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  vpc_channels.[N]
    array<string>    VPC channel list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "size": 2,
  "total": 2,
  "vpc_channels": [
    {
      "balance_strategy": 1,
      "create_time": "2020-07-23T07:24:33Z",
      "id": "105c6902457144a4820dff8b1ad63331",
      "member_type": "instance",
      "name": "channel 1",
      "port": 8080,
      "status": 1,
      "type": 1
    },
    {
      "balance_strategy": 2,
      "create_time": "2020-07-23T07:11:57Z",
      "id": "56a7d7358e1b42459c9d730d65b14e59",
      "member_type": "ip",
      "name": "channel 2",
      "port": 8088,
      "status": 1,
      "type": 2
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
