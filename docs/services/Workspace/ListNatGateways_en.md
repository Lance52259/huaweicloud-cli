# ListNatGateways

Queries NAT gateways.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/nat-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --created_at
    optional    string    query    Creation time of the public NAT gateway. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  --description
    optional    string    query    Public NAT gateway description, which contains up to 255 characters.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is associated with the public NAT gateway when the gateway is created.
  --id
    optional    string    query    Public NAT gateway ID.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page. The value ranges from 1 to 2,000. Default value: **2,000**.
  --name
    optional    string    query    Public NAT gateway name, which contains up to 64 characters in digits, letters, underscores (_), and hyphens (-).
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --router_id
    optional    string    query    VPC ID.
  --spec
    optional    array<string>    query    Public NAT gateway specifications. Options: **1**: small type, which supports up to 10,000 SNAT connections. **2**: medium type, which supports up to 50,000 SNAT connections. **3**: large type, which supports up to 200,000 SNAT connections. **4**: extra-large type, which supports up to 1 million SNAT connections.
  --status
    optional    array<string>    query    Public NAT gateway status.
    Options:
    
    **ACTIVE**
    **PENDING_CREATE**
    **PENDING_UPDATE**
    **PENDING_DELETE**
    **INACTIVE**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListNatGateways --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListNatGateways --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_at": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "router_id": "value",
    "spec": [
      "value1"
    ],
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListNatGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  nat_gateways.[N].id
    string    Gateway instance ID.
  nat_gateways.[N].tenant_id
    string    Project ID.
  nat_gateways.[N].name
    string    Public NAT gateway name, which contains up to 64 characters.
  nat_gateways.[N].description
    string    Public NAT gateway description, which contains up to 255 characters.
  nat_gateways.[N].spec
    string    Public NAT gateway specifications. Options: **1**: small type, which supports up to 10,000 SNAT connections. **2**: medium type, which supports up to 50,000 SNAT connections. **3**: large type, which supports up to 200,000 SNAT connections. **4**: extra-large type, which supports up to 1 million SNAT connections.
  nat_gateways.[N].status
    string    Public NAT gateway status.
    Options:
    **ACTIVE**
    **PENDING_CREATE**
    **PENDING_UPDATE**
    **PENDING_DELETE**
    **INACTIVE**
  nat_gateways.[N].admin_state_up
    string    Public NAT gateway name, which contains up to 64 characters.
    Whether the NAT gateway is frozen. Options:
    **true**: unfrozen
    **false**: frozen
  nat_gateways.[N].created_at
    string    Creation time of the public NAT gateway. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  nat_gateways.[N].router_id
    string    VPC ID.
  nat_gateways.[N].internal_network_id
    string    Network ID of the downstream interface (the next hop of DVR) of the public NAT gateway. DVR is Distributed Virtual Routing.
  nat_gateways.[N].enterprise_project_id
    string    Enterprise project ID, which is associated with the public NAT gateway when the gateway is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nat_gateways": [
    {
      "admin_state_up": "string",
      "created_at": "string",
      "description": "string",
      "enterprise_project_id": "string",
      "id": "string",
      "internal_network_id": "string",
      "name": "string",
      "router_id": "string",
      "spec": "string",
      "status": "string",
      "tenant_id": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
