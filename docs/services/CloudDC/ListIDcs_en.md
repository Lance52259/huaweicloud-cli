# ListIDcs

This API is used to query the IDC list.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/idcs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC ListIDcs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ListIDcs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC ListIDcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
