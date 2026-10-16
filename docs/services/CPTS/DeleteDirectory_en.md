# DeleteDirectory

This API is used to delete a directory.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/test-suites/{{test_suite_id}}/directory/{{directory_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --directory_id
    required    integer    path    Directory ID.
  --test_suite_id
    required    integer    path    Test project ID.
```

## Examples

```bash
hcloud CPTS DeleteDirectory --cli-profile=profileName --project_id=value --directory_id=1 --test_suite_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
