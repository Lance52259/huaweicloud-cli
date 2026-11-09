# ListCentralNetworksByTags

This API is used to query central networks by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-networks/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --tags.[N].key
    required    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCentralNetworksByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworksByTags/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCentralNetworksByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  central_networks.[N]
    array<string>    Central network.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_networks": [
    {
      "created_at": "2023-10-09T06:22:40.856Z",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "name": "name",
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T06:22:40.856Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "0b6ba65808f9d7277f916d44845d271c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
