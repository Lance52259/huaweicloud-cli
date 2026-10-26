# ShowPeerLink

This API is used to query details about a peer link of a global DC gateway.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}/peer-links/{{peer_link_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --global_dc_gateway_id
    required    string    path    Specifies the global DC gateway ID.
  --peer_link_id
    required    string    path    Specifies the peer link of the global DC gateway.
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ShowPeerLink --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ShowPeerLink --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "global_dc_gateway_id": "value",
    "peer_link_id": "value",
    "project_id": "value"
  },
  "query": {
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ShowPeerLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  peer_link
    string    -
  peer_link.bandwidth_info
    string    -
  peer_link.bandwidth_info.bandwidth_size
    integer    Specifies the bandwidth.
  peer_link.bandwidth_info.gcb_id
    string    Specifies the global connection bandwidth ID.
  peer_link.create_owner
    string    Specifies the cloud service where the peer link is used.
    
    - **cc**: Cloud Connect
    - **dc**: Direct Connect
  peer_link.created_time
    string    Specifies the time when the peer link was added.
  peer_link.description
    string    Provides supplementary information about the peer link.
  peer_link.global_dc_gateway_id
    string    Specifies the ID of the global DC gateway that the peer link is added for.
  peer_link.id
    string    Specifies the peer link ID.
  peer_link.instance_id
    string    Specifies the ID of the instance associated with the peer link.
  peer_link.name
    string    Specifies the name of the peer link.
  peer_link.peer_site
    string    -
  peer_link.peer_site.gateway_id
    string    Specifies the peer gateway ID.
  peer_link.peer_site.link_id
    string    Specifies the connection ID of the peer gateway at the peer site. For example, if the peer gateway is an enterprise router, this parameter is set to the attachment ID. If the peer gateway is a global DC gateway, this parameter is set to the peer link ID.
  peer_link.peer_site.project_id
    string    Specifies the project ID of the peer site.
  peer_link.peer_site.region_id
    string    Specifies the region ID of the peer site.
  peer_link.peer_site.site_code
    string    Specifies the site information of the global DC gateway.
  peer_link.peer_site.type
    string    Specifies the type of the peer gateway.
    
    - **er**: enterprise router
    - **GDGW**: global DC gateway
  peer_link.reason
    string    Specifies the cause of the failure to add the peer link.
  peer_link.status
    string    -
  peer_link.tenant_id
    string    Specifies the tenant ID.
  peer_link.updated_time
    string    Specifies the time when the peer link was updated.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "peer_link": {
    "bandwidth_info": {
      "bandwidth_size": 0,
      "gcb_id": "string"
    },
    "create_owner": "string",
    "created_time": "string",
    "description": "A peer link to an enterprise router in CN North-Beijing4",
    "global_dc_gateway_id": "f7b10579-74ee-4bb7-b2e2-74bfae081efd",
    "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
    "instance_id": "0851a5e0-6623-42c2-bb02-b8956e313dd8",
    "name": "peer_to_BJ4",
    "peer_site": {
      "gateway_id": "string",
      "link_id": "string",
      "project_id": "cn-north4",
      "region_id": "cn-north4",
      "site_code": "area-subArea-city",
      "type": "ER"
    },
    "reason": "global-dc-gateway-to-bj-region",
    "status": "ACTIVE",
    "tenant_id": "cef6293371db41929ffd7459d5fd6e01",
    "updated_time": "string"
  },
  "request_id": "e09daf2d-7689-4815-812e-bd9e12a53906"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
