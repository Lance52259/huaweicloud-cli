# UpdateInstance

This API is used to modify instance information.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of an instance.
    **Constraints**
    0–1024 characters. [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs)
    
    The backslash (\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\) before the characters, for example, **\\\\\** and **\\\"**.
    **Range**
    N/A
    **Default Value**
    N/A
  --enable_acl
    optional    boolean    body    **Definition**
    Whether to enable ACL.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --enable_publicip
    optional    boolean    body    **Definition**
    Whether to enable public access.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    body    **Definition**
    Instance name.
    **Constraints**
    An instance name consists of 4 to 64 characters including letters, digits, and hyphens (-) and must start with a letter.
    **Range**
    N/A
    **Default Value**
    N/A
  --publicip_id
    optional    string    body    **Definition**
    ID of the EIP bound to the instance.
    **Constraints**
    Use commas (,) to separate multiple EIP IDs.
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
    **Range**
    N/A
    **Default Value**
    N/A
  --security_group_id
    optional    string    body    **Definition**
    Security group ID.
    You can call the API for querying security groups to obtain the security group ID. The security group ID is in the response body. For details, see *Virtual Private Cloud API Reference*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud RocketMQ UpdateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ UpdateInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enable_acl": true,
    "enable_publicip": true,
    "enterprise_project_id": "value",
    "name": "value",
    "publicip_id": "value",
    "security_group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
