# ListDbCacheMappings

This API is used to query the memory mapping list and details based on specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dbcache/mappings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    **Definition**
    Mapping ID, which can be obtained by calling the API for querying the memory mapping list and details.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    100
  --name
    optional    string    query    **Definition**
    Mapping name. If you enter a name starting with an asterisk (*), fuzzy search results are returned. If you enter a valid name, an exact result is returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    The value must be a non-negative integer.
    **Range**
    >=0
    **Default Value**
    0: The query starts from the first data record.
  --source_instance_id
    optional    string    query    **Definition**
    Source instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --source_instance_name
    optional    string    query    **Definition**
    Source instance name. If you enter a name starting with an asterisk (*), fuzzy search results are returned. If you enter a valid name, an exact result is returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --target_instance_id
    optional    string    query    **Definition**
    Target instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --target_instance_name
    optional    string    query    **Definition**
    Target instance name. If you enter a name starting with an asterisk (*), fuzzy search results are returned. If you enter a valid name, an exact result is returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDBforNoSQL ListDbCacheMappings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListDbCacheMappings --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "source_instance_id": "value",
    "source_instance_name": "value",
    "target_instance_id": "value",
    "target_instance_name": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListDbCacheMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dbcache_mappings": [
    {
      "created": "2024-01-17T07:05:52",
      "id": "0231e002-d278-4df8-815c-8284164168e5",
      "name": "dbcache_rule_01",
      "rule_count": 10,
      "source_instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin01",
      "source_instance_name": "source_name",
      "status": "normal",
      "target_instance_id": "9136fd2a9fcd405ea4674276ce36dae8in12",
      "target_instance_name": "target_name",
      "updated": "2024-01-20T08:07:02"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
