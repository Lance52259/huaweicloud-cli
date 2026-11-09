# ListMemberGroups

This API is used to query backend server groups of a VPC channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/member-groups`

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
  --dict_code
    optional    string    query    Dictionary code.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    This parameter is currently not supported.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --member_group_name
    optional    string    query    Backend server group name of the VPC channel.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. Separate multiple parameter names with commas (,).
    
    Currently, member_group_name is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListMemberGroups/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListMemberGroups/v2 --skeleton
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
    "dict_code": "value",
    "limit": 1,
    "member_group_name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListMemberGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  member_groups.[N]
    array<string>    Backend server groups of the VPC channel.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "member_groups": [
    {
      "create_time": "2020-07-23T07:24:33Z",
      "dict_code": "",
      "member_group_id": "105c6902457144a4820dff8b1ad63331",
      "member_group_name": "vpc_member_group",
      "member_group_remark": "remark",
      "member_group_weight": 1,
      "microservice_labels": [],
      "microservice_port": 0,
      "microservice_version": "",
      "update_time": "2020-07-23T07:24:33Z"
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist,id:56a7d7358e1b42459c9d730d65b14e59"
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
