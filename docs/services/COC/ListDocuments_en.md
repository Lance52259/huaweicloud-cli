# ListDocuments

Querying the Custom Job List.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/documents`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --creator
    optional    string    query    Creator
  --document_type
    optional    string    query    Type of Job Executed
    Enumerated value:Public/NORMAL
    The default value is NORMAL.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Pagination parameter: maximum number of records returned on each page
  --name_like
    optional    string    query    Job name (obscure)
  --offset
    optional    string    query    Offset
```

## Examples

1. Run `hcloud COC ListDocuments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListDocuments --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "creator": "value",
    "document_type": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name_like": "value",
    "offset": "value"
  }
}
```

```bash
hcloud COC ListDocuments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].total
    integer    Total Number
  [N].data.[N].document_id
    string    Job UUID
  [N].data.[N].name
    string    Job Name
  [N].data.[N].create_time
    string    Creation time
  [N].data.[N].update_time
    string    Update Time
  [N].data.[N].version
    string    Job version, for example, v1
  [N].data.[N].creator
    string    Creator
  [N].data.[N].modifier
    string    Modifier
  [N].data.[N].enterprise_project_id
    string    Enterprise project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
