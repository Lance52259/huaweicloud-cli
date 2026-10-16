# UpdateInstanceRemark

This API is used to modify the description of an instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/remark`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --remark
    required    string    body    Instance remarks.
    The length cannot exceed 64 characters. The carriage return character and the following special characters are not supported >!<"&'=
```

## Examples

```bash
hcloud DDS UpdateInstanceRemark --cli-profile=profileName --project_id=value --instance_id=value --remark=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
