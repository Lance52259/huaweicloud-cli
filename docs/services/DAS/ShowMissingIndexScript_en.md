# ShowMissingIndexScript

get missing index script

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/missing-index/get-missing-index-script`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --equality_columns
    required    string    query    equal column
  --included_columns
    required    string    query    included columns
  --inequality_columns
    required    string    query    unequal column
  --object_id
    required    string    query    object ID
  --table_name
    required    string    query    Table name
```

## Examples

1. Run `hcloud DAS ShowMissingIndexScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowMissingIndexScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "equality_columns": "value",
    "included_columns": "value",
    "inequality_columns": "value",
    "object_id": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DAS ShowMissingIndexScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  script
    string    index script
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
