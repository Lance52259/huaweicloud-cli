# ListWksEdgeSites

Queries edge sites.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/wks-edge-sites`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    optional    string    query    Queries by edge AZ ID.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 1000 and defaults to **1000**.
  --name
    optional    string    query    Queries edge sites by name.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --status
    optional    string    query    Queries by edge site deployment status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListWksEdgeSites --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListWksEdgeSites --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListWksEdgeSites --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  wks_edge_sites.[N].id
    string    Edge site ID.
  wks_edge_sites.[N].name
    string    Edge site name.
  wks_edge_sites.[N].description
    string    Edge site description.
  wks_edge_sites.[N].availability_zone_id
    string    AZ ID of the edge site.
  wks_edge_sites.[N].address
    string    Deployment location.
  wks_edge_sites.[N].status
    string    Edge site deployment status.
    - **initial**: to be deployed
    - **deploying**: being deployed
    - **available**
    - **unavailable**
  wks_edge_sites.[N].created_at
    string    Time when the edge site is created.
  wks_edge_sites.[N].updated_at
    string    Time when the edge site is updated.
  wks_edge_sites.[N].cpu_usage_rate
    number    CPU usage.
  wks_edge_sites.[N].memory_usage_rate
    number    Memory usage.
  wks_edge_sites.[N].capacity_usage_rate
    number    Storage usage.
  wks_edge_sites.[N].site_info.id
    string    ID of the Workspace edge site.
  wks_edge_sites.[N].site_info.status
    string    Huawei Cloud Workspace service status.
    - **PREPARING**: to be subscribed
    - **SUBSCRIBING**: being subscribed
    - **SUBSCRIBED**: subscribed
    - **SUBSCRIPTION_FAILED**: subscription failed
    - **DEREGISTERING**: being unsubscribed
    - **DEREGISTRATION_FAILED**: unsubscription failed
    - **CLOSED**: unsubscribed and not subscribed yet
  total_count
    integer    Total number of sites.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 0,
  "wks_edge_sites": [
    {
      "address": "string",
      "availability_zone_id": "string",
      "capacity_usage_rate": 0,
      "cpu_usage_rate": 0,
      "created_at": "string",
      "description": "string",
      "id": "string",
      "memory_usage_rate": 0,
      "name": "string",
      "site_info": {
        "id": "string",
        "status": "string"
      },
      "status": "string",
      "updated_at": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
