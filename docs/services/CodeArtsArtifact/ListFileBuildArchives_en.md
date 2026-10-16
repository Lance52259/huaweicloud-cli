# ListFileBuildArchives

This API is used to query the build archive package list by page.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/files/archives`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_id
    optional    string    query    Build ID.
  --build_no
    optional    string    query    Build No.
  --page_no
    optional    integer    query    Number of pages.
  --page_size
    optional    integer    query    Number of records on each page.
  --parent_id
    optional    string    query    Parent node ID.
  --repo_branch
    optional    string    query    CodeHub repository branch.
```

## Examples

1. Run `hcloud CodeArtsArtifact ListFileBuildArchives --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListFileBuildArchives --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "build_id": "value",
    "build_no": "value",
    "page_no": 1,
    "page_size": 1,
    "parent_id": "value",
    "repo_branch": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListFileBuildArchives --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Result status
  trace_id
    string    Request id
  result
    object    Returned result of the request. The return value varies according to the API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "delete file success!",
  "status": "success",
  "trace_id": "143006-1700618253925-55"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
