# ListIDcs

This API is used to query the IDC list.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/idcs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    query    Region.
  --limit
    optional    string    query    Page size. The value range is **1** to **2000**. The default value is **2000**.
  --marker
    optional    string    query    ID of the last record on the previous page.
  --order
    optional    string    query    Sorting order (ascending or descending).
```

## Examples

1. Run `hcloud CloudDC ListIDcs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ListIDcs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "marker": "value",
    "order": "value",
    "region": "value"
  }
}
```

```bash
hcloud CloudDC ListIDcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  idcs.[N].name
    string    IDC name.
  idcs.[N].irack_num
    integer    Number of racks.
  idcs.[N].id
    string    id
  idcs.[N].region
    string    Region.
  idcs.[N].description
    string    IDC description.
  page_info.next_marker
    string    Query address of the next page.
  page_info.previous_marker
    string    Query address of the previous page.
  page_info.current_count
    integer    Number of items returned on this page.
  count
    integer    The total number of idcs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "idcs": [
    {
      "description": "string",
      "id": "string",
      "irack_num": 0,
      "name": "string",
      "region": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
