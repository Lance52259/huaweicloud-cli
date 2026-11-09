# ListCentralNetworkCapabilities

This API is used to query central network capabilities.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/capabilities`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --capability
    optional    array    query    Capabilities. Multiple capabilities can be queried.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCentralNetworkCapabilities/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworkCapabilities/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "capability": [
      "central-network.is-support"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCentralNetworkCapabilities/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  capabilities.[N]
    array<string>    Details about central network capabilities.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capabilities": [
    {
      "capability": "central-network.is-support",
      "domain_id": "XXX",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "specifications": {
        "is_support": true
      }
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
