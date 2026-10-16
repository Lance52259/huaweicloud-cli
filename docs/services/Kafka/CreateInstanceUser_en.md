# CreateInstanceUser

This API is used to create a user for a Kafka instance for which SASL is enabled. [For Kafka instances created before July 15, 2023, a maximum of 20 users can be created for each instance. For Kafka instances created since July 15, 2023, a maximum of 500 users can be created for each instance.](tag:hws,hws_hk)[A maximum of 500 users can be created for an instance.](tag:fcs,ax,hcs)

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --user_name
    required    string    body    Username.
    
    This parameter is mandatory for creating a user.
  --user_passwd
    required    string    body    Password.
    
    This parameter is mandatory for creating a user.
    
    The password must be different from the username.
    The password must meet the following complexity requirements:
    - Can contain 8 to 32 characters.
    - Must contain at least three of the following character types:
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters include (`~!@#$ %^&*()-_=+\|[{}]:'",<.>/?) and spaces, and cannot start with a hyphen (-).
  --user_desc
    optional    string    body    User description.
```

## Examples

1. Run `hcloud Kafka CreateInstanceUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateInstanceUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "user_desc": "value",
    "user_name": "value",
    "user_passwd": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateInstanceUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
