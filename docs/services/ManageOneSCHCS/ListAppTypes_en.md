# ListAppTypes

Query the application types list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/types`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 50.
  --name
    optional    string    query    Indicates the application department.
  --start
    optional    integer    query    Start page of the pagination query.
  --type_id
    optional    string    query    Indicates the type id.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListAppTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAppTypes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "start": 1,
    "type_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAppTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actual_total": 2,
  "total": 2,
  "types": [
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345asdfg",
      "name": "big data1"
    },
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345tgtgtgtgt",
      "name": "big data2"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
