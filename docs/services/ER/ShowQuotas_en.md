# ShowQuotas

Query the usage of various resources of tenants, such as the usage of enterprise routers and the usage of VPC attachments.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --erId
    optional    array    query    enterprise router ID
  --routeTableId
    optional    array    query    route table ID
  --type.[N]
    optional    array<string>    query    Quota types that support filtering:
    - er_instance: Quotas and usage for enterprise router instances
    - dc_attachment: Quotas and usage for dc attachment
    - vpc_attachment: Quotas and usage for vpc attachment
    - vpn_attachment: Quotas and usage for vpn attachment
    - peering_attachment: Quotas and usage for peering attachment
    - can_attachment: Quotas and usage for can attachment
    - route_table: Quotas and usage for route table
    - static_route: Quotas and usage for static route
    - vpc_er: The number of enterprise routers that each vpc can access and the current usage
    - flow_log: The number of flow logs that can be created per attachment
  --vpcId
    optional    array    query    VPC ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ShowQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ShowQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "erId": [
      "value1"
    ],
    "routeTableId": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ],
    "vpcId": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota_key": "er_instance",
      "quota_limit": 1,
      "unit": "count",
      "used": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
