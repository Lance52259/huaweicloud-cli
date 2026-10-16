# ListProjectTestCase

Querying a Case Tree

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/test-suites/{{test_suite_id}}/directory`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --test_suite_id
    required    integer    path    Test project ID.
```

## Examples

```bash
hcloud CPTS ListProjectTestCase --cli-profile=profileName --project_id=value --test_suite_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "directory": [
    {
      "create_time": "2022-09-02T11:12:04.308643+08:00",
      "id": 57667,
      "name": "directory1",
      "parent_id": 0,
      "status": 1,
      "type": 1,
      "update_time": "2022-09-02T11:12:04.315547+08:00"
    }
  ],
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
