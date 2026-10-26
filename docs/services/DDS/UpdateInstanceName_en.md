# UpdateInstanceName

This API is used to modify a DB instance name.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/modify-name`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --new_instance_name
    required    string    body    Specifies the DB instance name. The DB instance name of the same DB engine is unique for the same tenant.
    The value must be 4 to 64 characters in length and start with a letter (from A to Z or from a to z).
    It is case-sensitive and can contain only letters, digits (from 0 to 9), hyphens (-), and underscores (_).
```

## Examples

```bash
hcloud DDS UpdateInstanceName --cli-profile=profileName --project_id=value --instance_id=value --new_instance_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
