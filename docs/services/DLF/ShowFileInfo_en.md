# ShowFileInfo

Checking the Jobs and Scripts Imported to the Job File

- Service: DLF (DLF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/jobs/check-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --path
    optional    string    body    File path on OBS
```

## Examples

```bash
hcloud DLF ShowFileInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].name
    string    -
  jobs.[N].path
    string    -
  jobs.[N].params
    object    -
  scripts.[N].name
    string    -
  scripts.[N].path
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
