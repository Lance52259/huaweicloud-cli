# ListSiteNetworkCapabilities

This API is used to query the list of site network capabilities.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/site-network/capabilities`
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
  --specification
    optional    array    query    Site network capabilities. Multiple capabilities can be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListSiteNetworkCapabilities/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListSiteNetworkCapabilities/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "specification": [
      "site-network.is-support"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListSiteNetworkCapabilities/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    array<string>    Details about site network capabilities.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capabilities": [
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "1b7de9bb-e222-45b0-a3c2-65210349e578",
      "is_support": true,
      "specification": "site-network.is-support"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "bd231847-18a6-4ae3-adc0-0b0c1d706634",
      "is_support_enterprise_project": true,
      "specification": "site-network.is-support-enterprise-project"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "af56b862-ad14-4b8b-8919-1eef0bc08913",
      "is_support_tag": true,
      "specification": "site-network.is-support-tag"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "d4ed18c8-8ec8-4022-98b7-8fbb5ca487a5",
      "is_support_intra_region": false,
      "specification": "site-network.is-support-intra-region"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "de73beea-9104-43e6-888e-2513883091af",
      "specification": "site-network.support-topologies",
      "support_topologies": [
        "P2P"
      ]
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "892a448c-62bd-46c9-aca0-44f1a7bb3eda",
      "specification": "site-network.support-regions",
      "support_regions": [
        "region-abc",
        "region-def"
      ]
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "8f6adfa5-517a-4a52-b04e-6b2e90836b01",
      "specification": "site-network.support-locations",
      "support_locations": [
        "Access point."
      ]
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "57b48e0b-16c7-4f32-9092-81e0816d7e74",
      "size_range": {
        "max": 100,
        "min": 10
      },
      "specification": "site-connection-bandwidth.size-range"
    },
    {
      "charge_mode": [
        "bwd"
      ],
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "fc04670b-d8c9-4551-b128-ef65693ec3ef",
      "specification": "site-connection-bandwidth.charge-mode"
    }
  ],
  "page_info": {
    "current_count": 9
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
