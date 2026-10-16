# CreateMemberGroup

When creating a backend server group for a VPC channel, you can determine whether to associate backend instances with the group to facilitate backend server node management. 

If a backend server group with the specified name already exists, the backend server group information is updated. If the request body contains multiple backend server definitions with the same address, the first definition is used.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/member-groups`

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
  --member_groups.[N].dict_code
    optional    string    body    Dictionary code of the backend server group.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    Currently, this parameter is not supported.
  --member_groups.[N].member_group_name
    optional    string    body    Name of the VPC channel's backend server group. It can contain 3 to 64 characters, starting with a letter. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --member_groups.[N].member_group_remark
    optional    string    body    Description of the backend server group.
  --member_groups.[N].member_group_weight
    optional    integer    body    Weight of the backend server group.
    
    If the server group contains servers and a weight has been set for it, the weight is automatically used to assign weights to servers in this group.
  --member_groups.[N].microservice_labels.[N].label_name
    optional    string    body    Tag name.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  --member_groups.[N].microservice_labels.[N].label_value
    optional    string    body    Tag value.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  --member_groups.[N].microservice_port
    optional    integer    body    Port of the backend server group. This parameter is supported only when the VPC channel type is microservice. If the port number is 0, all addresses in the backend server group use the original load balancing port to inherit logic.
  --member_groups.[N].microservice_version
    optional    string    body    Version of the backend server group. This parameter is supported only when the VPC channel type is microservice.
  --member_groups.[N].reference_vpc_channel_id
    optional    string    body    ID of the reference load balance channel. This parameter is supported only when the VPC channel type is reference (vpc_channel_type=reference).
```

## Examples

1. Run `hcloud APIG CreateMemberGroup/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateMemberGroup/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "member_groups": [
      {
        "dict_code": "value",
        "member_group_name": "value",
        "member_group_remark": "value",
        "member_group_weight": 1,
        "microservice_labels": [
          {
            "label_name": "value",
            "label_value": "value"
          }
        ],
        "microservice_port": 1,
        "microservice_version": "value",
        "reference_vpc_channel_id": "value"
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

```bash
hcloud APIG CreateMemberGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "member_groups": [
    {
      "create_time": "2020-07-23T07:24:33Z",
      "member_group_id": "105c6902457144a4820dff8b1ad63331",
      "member_group_name": "vpc_member_group",
      "member_group_remark": "",
      "member_group_weight": 10,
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
  "error_msg": "The request parameters must be specified, parameter name:name"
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
