# ListProjectSets

This API is used to query a project set.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/test-suites`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of queried records.
  --offset
    optional    integer    query    Query offset.
```

## Examples

```bash
hcloud CPTS ListProjectSets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "CPTS.00000000",
  "message": "success",
  "projects": [
    {
      "CreateTime": "2021-07-12T14:41:51+08:00",
      "UpdateTime": "2021-07-12T14:41:51+08:00",
      "description": "description",
      "external_params": {},
      "id": 1,
      "name": "name",
      "source": 0,
      "variables_no_file": []
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
