# ListModelTypes

Query model types that meet the query criteria.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/workorder/v3.0/model-types`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --app_id
    optional    string    query    Application ID.
  --id
    optional    string    query    Type ID.
  --limit
    optional    integer    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --name
    optional    string    query    Name.
  --start
    optional    integer    query    Indicates the start value for a pagination query. The value ranges from 0 to 999999999.The default value is 0.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListModelTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListModelTypes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "app_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListModelTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "list": [],
  "total": 10
}
```

## Common Error Codes

No built-in error code data for this service.
