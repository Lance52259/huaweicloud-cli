# CreatePeerLink

This API is used to add a peer link between a global DC gateway and an enterprise router or another global DC gateway.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}/peer-links`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --global_dc_gateway_id
    required    string    path    Specifies the global DC gateway ID.
  --peer_link.name
    required    string    body    Specifies the name of the peer link.
  --peer_link.peer_site.gateway_id
    required    string    body    Specifies the ID of enterprise router that the global DC gateway is attached to.
  --peer_link.peer_site.project_id
    required    string    body    Specifies the project ID of the enterprise router that the global DC gateway is attached to.
  --peer_link.peer_site.region_id
    required    string    body    Specifies the region ID of the enterprise router that the global DC gateway is attached to.
  --peer_link.description
    optional    string    body    Provides supplementary information about the peer link.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC CreatePeerLink --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreatePeerLink --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "peer_link": {
      "description": "value",
      "name": "value",
      "peer_site": {
        "gateway_id": "value",
        "project_id": "value",
        "region_id": "value"
      }
    }
  },
  "path": {
    "global_dc_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC CreatePeerLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  peer_link
    string    -
  peer_link.bandwidth_info
    string    -
  peer_link.bandwidth_info.bandwidth_size
    integer    Specifies the bandwidth.
  peer_link.bandwidth_info.gcb_id
    string    Specifies the global connection bandwidth ID.
  peer_link.created_time
    string    Specifies the time when the peer link was added.
  peer_link.description
    string    Provides supplementary information about the peer link.
  peer_link.global_dc_gateway_id
    string    Specifies the global DC gateway ID.
  peer_link.id
    string    Specifies the peer link ID.
  peer_link.instance_id
    string    Specifies the peer link ID.
  peer_link.name
    string    Specifies the peer link name.
  peer_link.peer_site
    string    -
  peer_link.peer_site.gateway_id
    string    Specifies the global DC gateway ID.
  peer_link.peer_site.link_id
    string    Specifies the peer link ID.
  peer_link.peer_site.project_id
    string    Specifies the project ID.
  peer_link.peer_site.region_id
    string    Specifies the site ID.
  peer_link.peer_site.site_code
    string    Specifies the site code.
  peer_link.peer_site.type
    string    Specifies the peer link type.
  peer_link.reason
    string    Specifies the cause of the failure to add the peer link.
  peer_link.status
    string    Specifies the status of the peer link.
    
    - **ACTIVE**: The peer link is normal.
    - **ERROR**: The peer link is abnormal.
  peer_link.tenant_id
    string    Specifies the tenant ID.
  peer_link.updated_time
    string    Specifies the time when the peer link was updated.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "peer_link": {
    "bandwidth_info": {
      "bandwidth_size": 0,
      "gcb_id": "string"
    },
    "created_time": "string",
    "description": "string",
    "global_dc_gateway_id": "string",
    "id": "string",
    "instance_id": "string",
    "name": "string",
    "peer_site": {
      "gateway_id": "string",
      "link_id": "string",
      "project_id": "string",
      "region_id": "string",
      "site_code": "string",
      "type": "string"
    },
    "reason": "string",
    "status": "string",
    "tenant_id": "string",
    "updated_time": "string"
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
