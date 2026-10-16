# ListAllTypeInstances

Query all types of instance list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/all-type-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cur_page
    optional    integer    query    Page number
  --engine_type
    optional    string    query    Database engine type
  --id
    optional    string    query    Instance ID
  --name
    optional    string    query    Instance name
  --network_type
    optional    string    query    Database source type
  --per_page
    optional    integer    query    Number of records per page
```

## Examples

1. Run `hcloud DAS ListAllTypeInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListAllTypeInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "engine_type": "value",
    "id": "value",
    "name": "value",
    "network_type": "value",
    "per_page": 1
  }
}
```

```bash
hcloud DAS ListAllTypeInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  entry_names.[N]
    array<string>    entry names
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
