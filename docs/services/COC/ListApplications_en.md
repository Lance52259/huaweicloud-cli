# ListApplications

Query application.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/applications`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    Pagination parameter: maximum number of records returned on each page.
  --code
    optional    string    query    Application code
  --id_list
    optional    array<string>    query    Id list
  --marker
    optional    string    query    Pagination parameter: ID of the last record on the previous page.
  --name_like
    optional    string    query    Fuzzy query the application name
  --parent_id
    optional    string    query    Parent application id
```

## Examples

1. Run `hcloud COC ListApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListApplications --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "code": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name_like": "value",
    "parent_id": "value"
  }
}
```

```bash
hcloud COC ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    Application id
  data.[N].name
    string    Application name
  data.[N].code
    string    Application code
  data.[N].domain_id
    string    Domain id
  data.[N].parent_id
    string    Parent application id
  data.[N].description
    string    Application description
  data.[N].path
    string    Application path
  data.[N].is_collection
    boolean    Collection app or not
  data.[N].create_time
    string    Creation time
  data.[N].update_time
    string    Modification time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "code": "string",
      "description": "description",
      "domain_id": "string",
      "id": "string",
      "name": "COC",
      "parent_id": "string",
      "path": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
