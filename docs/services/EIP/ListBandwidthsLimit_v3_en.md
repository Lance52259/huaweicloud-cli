# ListBandwidthsLimit

Obtaining the EIP Bandwidth Limit List

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/eip-bandwidth-limits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_mode
    optional    string    query    Filtering by charge_mode
  --fields
    optional    array<string>    query    Only the specified fields are displayed. When ext-fields is used, fields are added to the default fields.
  --limit
    optional    integer    query    Number of records per page
  --marker
    optional    string    query    Paging Start Point
  --offset
    optional    integer    query    Paging Start Point
  --page_reverse
    optional    boolean    query    Page turning direction
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListBandwidthsLimit/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListBandwidthsLimit/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "fields": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListBandwidthsLimit/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eip_bandwidth_limits.[N].id
    string    - Function description: uniquely identifies an EIP.
  eip_bandwidth_limits.[N].charge_mode
    string    Bandwidth charging mode
  eip_bandwidth_limits.[N].min_size
    integer    Minimum size that can be purchased for this type of bandwidth.
  eip_bandwidth_limits.[N].max_size
    integer    Maximum size that can be purchased for this type of bandwidth.
  eip_bandwidth_limits.[N].ext_limit.min_ingress_size
    integer    - Minimum cloud access rate limit
  eip_bandwidth_limits.[N].ext_limit.max_ingress_size
    integer    -Maximum cloud access rate limit
  eip_bandwidth_limits.[N].ext_limit.ratio_95peak
    integer    95 Minimum charging rate
  page_info.previous_marker
    string    Indicates the marker value of the previous page during page turning.
  page_info.next_marker
    string    This parameter is used as the marker value of the next page during page turning.
  page_info.current_count
    integer    Total number of data records on the current page
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eip_bandwidth_limits": [
    {
      "charge_mode": "bandwidth",
      "ext_limit": null,
      "id": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6",
      "max_size": 500,
      "min_size": 1
    },
    {
      "charge_mode": "traffic",
      "ext_limit": null,
      "id": "8a6990e6-638c-4a80-9da7-3c1a465ccf59",
      "max_size": 2000,
      "min_size": 5
    }
  ],
  "page_info": [
    {
      "current_count": 2,
      "previous_marker": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6"
    }
  ],
  "request_id": "4e5945ddd409f306b3cb4fd921a45390"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
