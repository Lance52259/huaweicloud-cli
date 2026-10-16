# ShowAdhocResult

This API is used to obtain an ad hoc query result.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries/{{query_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --query_id
    required    string    path    Query ID.
  --workspace_id
    required    string    path    Workspace ID.
  --batch
    required    integer    query    Batch index.
```

## Examples

```bash
hcloud SecMaster ShowAdhocResult/v2 --cli-profile=profileName --project_id=value --query_id=value --workspace_id=value --batch=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  batch
    integer    Batch of data to be obtained. If the value is 0, the first query is performed.
  schema.[N].name
    string    Field name.
  schema.[N].logical_type
    object    Field type.
  schema.[N].alias
    string    Field alias.
  datarows.[N].[N]
    array<string>    Data rows, which are sorted by field type list.
  datarows_upsert.[N].[N].kind
    string    Data type.
  datarows_upsert.[N].[N].fields.[N]
    array<string>    Data row.
  total
    integer    Total number of statistical analysis results.
  size
    integer    Number of returned statistical analysis results.
  next
    integer    Whether there is a next batch of data.
  tips.error_code
    string    Error code.
  tips.error_key
    string    Error key.
  tips.module_name
    string    Module name.
  job_id
    string    UUID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batch": 0,
  "next": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
