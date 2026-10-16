# ShowResourceTags

Querying the Tag Information of a Specified Resource Instance

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource id
  --resource_type
    required    string    path    Resource type
  --limit
    optional    integer    query    Number of Query Records
  --offset
    optional    integer    query    Index Position Offset
```

## Examples

1. Run `hcloud DLI ShowResourceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ShowResourceTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DLI ShowResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of tags.
  tags
    array    List of tags.
  tags.key
    string    Key
  tags.value
    string    Value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
