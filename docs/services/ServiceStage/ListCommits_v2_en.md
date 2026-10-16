# ListCommits

This API is used to obtain the latest 10 project commits in a project.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v1/{{project_id}}/git/repos/{{namespace}}/{{project}}/commits`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Repo-Auth
    required    string    header    Authorization name.
  --namespace
    required    string    path    Namespace ID or URL code name.
  --project
    required    string    path    Repository project ID. If the value contains a slash (/), replace it with a colon (:).
  --ref
    optional    string    query    Branch or tag name. If it is not provided, use the default branch.
```

## Examples

1. Run `hcloud ServiceStage ListCommits/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListCommits/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "namespace": "value",
    "project": "value",
    "project_id": "value"
  },
  "query": {
    "ref": "value"
  }
}
```

```bash
hcloud ServiceStage ListCommits/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commits": [
    {
      "authored_date": "2016-09-18T14:18:47Z",
      "message": "Updating README",
      "sha": "ab37587f9e1ab7cf1021f4f0c017230dd615669b"
    },
    {
      "authored_date": "2016-09-18T13:29:18Z",
      "message": "Fix travis script",
      "sha": "61377a1af934fa694653cfe110a7a143a4a9adc4"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
