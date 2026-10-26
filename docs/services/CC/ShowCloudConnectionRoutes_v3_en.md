# ShowCloudConnectionRoutes

This API is used to query the details about a cloud connection route.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connection-routes/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud CC ShowCloudConnectionRoutes/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_connection_route": {
    "cloud_connection_id": "XXX",
    "destination": "192.168.1.0/24",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "project_id": "XXX",
    "region_id": "region-abc",
    "type": "vpc"
  },
  "request_id": "844d75196c487081d2a32187ea9d3757"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
