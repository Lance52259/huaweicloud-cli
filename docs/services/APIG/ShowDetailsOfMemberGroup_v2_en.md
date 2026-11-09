# ShowDetailsOfMemberGroup

This API is used to query a backend server group of a specified VPC channel.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/member-groups/{{member_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --member_group_id
    required    string    path    Backend server group ID of the VPC channel.
  --vpc_channel_id
    required    string    path    VPC channel ID.
```

## Examples

```bash
hcloud APIG ShowDetailsOfMemberGroup/v2 --cli-profile=profileName --project_id=value --instance_id=value --member_group_id=value --vpc_channel_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dict_code
    string    Dictionary code of the backend server group.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    Currently, this parameter is not supported.
  member_group_name
    string    Name of the VPC channel's backend server group. It can contain 3 to 64 characters, starting with a letter. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  member_group_remark
    string    Description of the backend server group.
  member_group_weight
    integer    Weight of the backend server group.
    
    If the server group contains servers and a weight has been set for it, the weight is automatically used to assign weights to servers in this group.
  microservice_labels.[N].label_name
    string    Tag name.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  microservice_labels.[N].label_value
    string    Tag value.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  microservice_port
    integer    Port of the backend server group. This parameter is supported only when the VPC channel type is microservice. If the port number is 0, all addresses in the backend server group use the original load balancing port to inherit logic.
  microservice_version
    string    Version of the backend server group. This parameter is supported only when the VPC channel type is microservice.
  reference_vpc_channel_id
    string    ID of the reference load balance channel. This parameter is supported only when the VPC channel type is reference (vpc_channel_type=reference).
  create_time
    string    Time when the backend server group is created.
  member_group_id
    string    ID of the backend server group of the VPC channel.
  update_time
    string    Time when the backend server group is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2020-07-23T07:24:33Z",
  "dict_code": "",
  "member_group_id": "105c6902457144a4820dff8b1ad63331",
  "member_group_name": "vpc_member_group",
  "member_group_remark": "",
  "microservice_labels": [],
  "microservice_port": 0,
  "microservice_version": "",
  "update_time": "2020-07-23T07:24:33Z"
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
