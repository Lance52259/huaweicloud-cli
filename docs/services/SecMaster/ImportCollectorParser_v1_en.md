# ImportCollectorParser

This API is used to import a collection parser.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --files
    required    file    formData    Array of imported files.
```

## Examples

1. Run `hcloud SecMaster ImportCollectorParser/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ImportCollectorParser/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "files": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ImportCollectorParser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  fail
    integer    Number of failed records.
  result.[N].file_name
    string    Parser file name.
  result.[N].parser_title
    string    Parser name.
  result.[N].success
    boolean    Whether the import is successful.
  success
    integer    Number of successes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail": 0,
  "result": [
    {
      "file_name": "Parser_20260110142411.json",
      "parser_title": "euleros parser",
      "success": true
    }
  ],
  "success": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
