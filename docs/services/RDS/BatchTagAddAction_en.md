# BatchTagAddAction

This API is used to add tags in batches.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 01 /v3/{{project_id}}/instances/{{instance_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --action
    required    string    body    Operation identifier (case sensitive), which is **create** during the creation operation.
  --tags.[N].key
    required    string    body    Tag key. Each tag key contains 1 to 128 Unicode characters.
    It can contain letters, digits, spaces, and special characters _.:=+-@, but cannot start or end with a space or start with **sys**.
  --tags.[N].value
    required    string    body    Tag value. Each tag value contains a maximum of 255 Unicode characters.
    It can be an empty string. It can contain letters, digits, spaces, and special characters _.:=+-@.
```

## Examples

1. Run `hcloud RDS BatchTagAddAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchTagAddAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS BatchTagAddAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
