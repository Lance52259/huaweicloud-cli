# CreateMemberGroup

On ROMA Connect APIC, create a VPC backend server group. You can determine whether to associate a VPC backend instance with a backend instance server group to manage backend server nodes.

 If the backend server group with the specified name already exists, the system updates the information about the backend server group. If the request body contains multiple backend server definitions with duplicate names, the first definition is used.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/member-groups`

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
  --member_groups.[N].dict_code
    optional    string    body    Dictionary code of the backend server group of the VPC channel.
    
     The code can contain letters, digits, and special characters (-_).
    
     Not supported currently.
  --member_groups.[N].member_group_name
    optional    string    body    Name of the backend server group of the VPC channel.
  --member_groups.[N].member_group_remark
    optional    string    body    Description of the backend server group of the VPC channel.
  --member_groups.[N].member_group_weight
    optional    integer    body    Weight of the backend server group of the VPC channel.
    
     If servers exist in the current server group and the weight value exists, the weight value is automatically used to assign weights.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateMemberGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateMemberGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "member_groups": [
      {
        "dict_code": "string",
        "member_group_name": "string",
        "member_group_remark": "string",
        "member_group_weight": 0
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
hcloud ROMA CreateMemberGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  member_groups.[N]
    array<string>    List of backend server groups of the VPC channel.
```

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
