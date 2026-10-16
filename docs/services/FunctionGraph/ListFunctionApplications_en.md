# ListFunctionApplications

This API is used to query applications.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/applications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Maximum number of data records returned in a request. Max.: 500. Default: 100.
  --marker
    optional    string    query    Start position of the current query. The default value is 0.
```

## Examples

```bash
hcloud FunctionGraph ListFunctionApplications --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  applications.[N].id
    string    Application ID.
  applications.[N].name
    string    Application name.
  applications.[N].status
    string    Application status.
  applications.[N].last_modified_time
    integer    Last modification time.
  applications.[N].description
    string    Application description.
  next_marker
    integer    Next read position.
  count
    integer    Total number of applications.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "applications": [
    {
      "description": "test function application",
      "id": "a2685d64-9bf6-481d-8845-0482271f99cc",
      "last_modified_time": 1699320954910,
      "name": "testApplication",
      "status": "repoFail"
    }
  ],
  "count": 1,
  "next_marker": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
