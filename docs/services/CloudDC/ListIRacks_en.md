# ListIRacks

After a user places an order, the user reports the intelligent rack list. This API is used to view the intelligent racks and the number of associated iMetal servers.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/iracks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    query    **Definition**:
    Site ID.
    **Constraints**:
    N/A
    **Value range**:
    Site ID.
    **Default value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Page size.
    **Constraints**:
    N/A
    **Value range**:
    [1,2000]
    **Default value**:
    2000
  --marker
    optional    string    query    **Definition**:
    ID of the last record on the previous page.
    **Constraints**:
    N/A
    **Value range**:
    Record ID.
    **Default value**:
    N/A
  --order
    optional    string    query    **Definition**:
    Sorting.
    **Constraints**:
    N/A
    **Value range**:
    **asc** and **desc**
    **Default value**:
    Not sorted
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC ListIRacks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ListIRacks --skeleton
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
hcloud CloudDC ListIRacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  iracks.[N].id
    string    id
  iracks.[N].name
    string    **Definition**:
    Rack name.
    **Constraints**:
    N/A
    **Value range**:
    The value can contain a maximum of 128 bytes, including letters, digits, underscores (_), hyphens (-), and periods (.). It cannot start with hyphens (-) or periods (.)
    **Default value**:
    N/A
  iracks.[N].dc
    string    **Definition**:
    IDC name.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 256 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
    **Default value**:
    N/A
  iracks.[N].region
    string    **Definition**:
    Site information.
    **Constraints**:
    N/A
    **Value range**:
    Site value.
    **Default value**:
  iracks.[N].location
    string    **Definition**:
    Rack location.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 128 characters.
    **Default value**:
    N/A
  iracks.[N].size
    string    **Definition**:
    Rack dimensions.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 128 characters.
    **Default value**:
    N/A
  iracks.[N].unit
    string    **Definition**:
    Rack U space.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 128 characters.
    **Default value**:
    N/A
  iracks.[N].power
    string    **Definition**:
    Rated power of a rack.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 128 characters. It cannot contain spaces or line breaks. 
    **Default value**:
    N/A
  iracks.[N].description
    string    **Definition**:
    Rack description.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 512 characters
    **Default value**:
    N/A
  iracks.[N].tags.[N].key
    string    Tag key. The value can contain up to 128 characters.
    The key must comply with the Huawei character set specifications.
  iracks.[N].tags.[N].value
    string    Value. Each value can contain up to 255 characters.
  iracks.[N].order_status
    string    Order status.
  iracks.[N].is_cloud_based
    string    **Definition**:
    Whether racks are managed on the cloud.
    **Constraints**:
    N/A
    **Value range**:
    **true**: Racks are managed on the cloud.
    **false**: Racks are not managed on the cloud.
    **Default value**:
    N/A
  iracks.[N].operation_status
    integer    Operation status.
  iracks.[N].freeze_effect
    integer    Resource frozen effect.
  iracks.[N].scene
    string    Freezing scenario.
  page_info.next_marker
    string    Query address of the next page.
  page_info.previous_marker
    string    Query address of the previous page.
  page_info.current_count
    integer    Number of items returned on this page.
  count
    integer    The total number of iracks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "iracks": [
    {
      "dc": "",
      "description": "",
      "freeze_effect": 0,
      "id": "",
      "is_cloud_based": "true",
      "location": "",
      "name": "",
      "operation_status": 0,
      "order_status": "",
      "power": "",
      "region": "cn-southwest-242",
      "scene": "string",
      "size": "",
      "tags": "",
      "unit": ""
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
