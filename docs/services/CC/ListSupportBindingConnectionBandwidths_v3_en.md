# ListSupportBindingConnectionBandwidths

This API is used to query the list of global connection bandwidths that meet the binding conditions.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/gcbandwidths/support-bindings`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --binding_service
    required    string    query    Instance type used for listing global connection bandwidths.
    
    - **Cloud Connect**: cloud connection
    - **GEIP**: global EIP
    - **GCN**: central network
    - **GSN**: site network
  --enterprise_project_id
    optional    array    query    Enterprise project IDs.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --local_area
    optional    string    query    Local access point.
    
    - If the bandwidth type is set to **region**, all multi-city bandwidths that meet the filtering criteria are returned. This field is not matched for filtering.
    - For other types, this field is used to match **local_area** of the backbone bandwidth.
    
    Additional filtering criteria: The optimal backbone bandwidth type is selected based on **local_area** and **remote_area** for filtering.
    
    Restrictions: **local_area** and **remote_area** can or cannot be left blank at the same time, and their site types must be the same.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --remote_area
    optional    string    query    Remote access point.
    
    - If the bandwidth type is set to **region**, all multi-city bandwidths that meet the filtering criteria are returned. This field is not matched for filtering.
    - For other types, this field is used to match **remote_area** of the backbone bandwidth.
    
    Additional filtering criteria: The optimal backbone bandwidth type is selected based on **local_area** and **remote_area** for filtering.
    
    Restrictions: **local_area** and **remote_area** can or cannot be left blank at the same time, and their site types must be the same.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListSupportBindingConnectionBandwidths/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListSupportBindingConnectionBandwidths/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "binding_service": "value",
    "enterprise_project_id": [
      "cb2c2ae5-cbda-476b-8243-01c09973552f"
    ],
    "limit": 10,
    "local_area": "value",
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "remote_area": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListSupportBindingConnectionBandwidths/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  globalconnection_bandwidths.[N]
    array<string>    Details about a global connection bandwidth.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "globalconnection_bandwidths": [
    {
      "binding_service": "CC",
      "bordercross": false,
      "charge_mode": "bwd",
      "created_at": "2024-01-24T08:26:41.914Z",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "enable_share": false,
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "frozen": false,
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "instances": [],
      "local_site_code": "site-def",
      "name": "name",
      "remote_site_code": "site-abc",
      "size": 100,
      "sla_level": "Au",
      "spec_code_id": "",
      "tags": [],
      "type": "Region",
      "updated_at": "2024-01-24T08:26:41.914Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
