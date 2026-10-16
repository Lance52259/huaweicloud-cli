# ShowGlossaryList

query tag list

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --create_user
    optional    string    query    create user
  --end
    optional    string    query    end time
  --limit
    optional    string    query    Limited quantity per page.default:10
  --name
    optional    string    query    tag name
  --offset
    optional    string    query    page num .default:0
  --sort_by
    optional    string    query    sort field.default: createTime
  --sort_order
    optional    string    query    sort order.default:desc
  --start
    optional    string    query    start time
  --type
    optional    string    query    label type. default: all
```

## Examples

1. Run `hcloud DataArtsStudio ShowGlossaryList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowGlossaryList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_user": "value",
    "end": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "sort_by": "value",
    "sort_order": "value",
    "start": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowGlossaryList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    count
  limit
    integer    pagination parameter limit
  offset
    integer    Paging parameter offset
  quota
    integer    quota
  tags.[N].name
    string    name
  tags.[N].description
    string    description
  tags.[N].guid
    string    guid
  tags.[N].create_user
    string    create_user
  tags.[N].create_time
    number    create_time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 20,
  "limit": 1,
  "offset": 1,
  "quota": 100,
  "tags": [
    {
      "create_time": 1663826213551,
      "create_user": "user_demo",
      "description": null,
      "guid": "b4412463-7253-4b60-8184-c938fe46d0aa",
      "name": "123"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
