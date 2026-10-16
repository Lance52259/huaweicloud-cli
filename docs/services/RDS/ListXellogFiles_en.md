# ListXellogFiles

get the xelLogFileList
get the xelLogFileList，and you can use /v3/{project_id}/instances/{instance_id}/xellog-download get the file's download message

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/xellog-files`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.the number range in [1, 100]。
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts
    from the *N*+1 piece of data. The value is **0** by default,
    indicating that the query starts from the first piece of data. The
    value cannot be a negative number.
```

## Examples

1. Run `hcloud RDS ListXellogFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListXellogFiles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListXellogFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "list": [
    {
      "file_name": "SQLTrace.xel",
      "file_size": "1024"
    },
    {
      "file_name": "SQLTrace2.xel",
      "file_size": "1024"
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
