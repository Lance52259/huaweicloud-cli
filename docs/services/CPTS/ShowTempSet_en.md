# ShowTempSet

This API is used to query a transaction set.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/all-templates/{{test_suite_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --test_suite_id
    required    integer    path    Test project ID.
  --limit
    optional    integer    query    Number of queried records.
  --offset
    optional    integer    query    Query offset.
```

## Examples

```bash
hcloud CPTS ShowTempSet --cli-profile=profileName --project_id=value --test_suite_id=1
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
  "message": "success",
  "temps": [
    {
      "description": "",
      "id": 114448,
      "is_quoted": false,
      "name": "temp1",
      "temp_type": 0,
      "update_time": "2022-07-20T17:49:20.984763+08:00"
    },
    {
      "description": "",
      "id": 115964,
      "is_quoted": false,
      "name": "temp2",
      "temp_type": 0,
      "update_time": "2022-07-20T17:38:12.696491+08:00"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
