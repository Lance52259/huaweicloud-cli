# ListVgwRouteTables

CAUTION：Existing Virtual Gateway relate by ER is not support querying route tables.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/vgw/{{vgw_id}}/routetables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vgw_id
    required    string    path    vgw_id
  --address_family
    optional    array    query    query by address_family
  --destination
    optional    array    query    query by destination
  --nexthop
    optional    array    query    query by nexthop
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListVgwRouteTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListVgwRouteTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  },
  "query": {
    "address_family": [
      "value1"
    ],
    "destination": [
      "value1"
    ],
    "nexthop": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListVgwRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  vgw_routetable.[N]
    array<string>    Provides route details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vgw_routetable": [
    {
      "address_family": "ipv4",
      "description": "string",
      "destination": "string",
      "gateway_id": "string",
      "id": "string",
      "nexthop": "string",
      "obtain_mode": "customized",
      "status": "ACTIVE",
      "tenant_id": "string",
      "type": "vif_peer"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
