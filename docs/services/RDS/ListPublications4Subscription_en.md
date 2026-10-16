# ListPublications4Subscription

This API is used to query available publications for an RDS for SQL Server instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/replication/publication-candidates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance Id.
  --limit
    optional    integer    body    Number of records returned by a query.
  --offset
    optional    integer    body    Index offset. The query starts from the next piece of data indexed by this parameter.
  --publication_instance_id
    optional    string    body    Publisher instance ID. If this parameter is not left blank, the publications of this instance are preferentially queried.
  --publication_instance_name
    optional    string    body    Publisher instance name (fuzzy match).
  --publication_name
    optional    string    body    Publication name (fuzzy match).
```

## Examples

1. Run `hcloud RDS ListPublications4Subscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListPublications4Subscription --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "limit": 1,
    "offset": 1,
    "publication_instance_id": "value",
    "publication_instance_name": "value",
    "publication_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListPublications4Subscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_publications": [
    {
      "instance_id": "1aa833000a124455a6801e83cca37e6ein04",
      "instance_name": "rds-instance-0101",
      "publication_id": "da4a33c7-7b36-4a7f-95df-92d72c5669a7",
      "publication_name": "pub_dbtest0103a"
    }
  ],
  "total_count": 1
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
