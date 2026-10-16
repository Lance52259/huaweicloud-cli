# KeystoneShowEndpoint

This API is used to query the details of an endpoint. An endpoint provides an entry to a specific service.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/endpoints/{{endpoint_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    ID of the endpoint to be queried.
```

## Examples

```bash
hcloud IAM KeystoneShowEndpoint/v3 --cli-profile=profileName --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  endpoint.service_id
    string    ID of the service to which the endpoint belongs.
  endpoint.region_id
    string    ID of the region to which the endpoint belongs.
  endpoint.links.self
    string    Resource link.
  endpoint.links.previous
    string    Previous resource link.
  endpoint.links.next
    string    Next resource link.
  endpoint.id
    string    Endpoint ID.
  endpoint.interface
    string    Plane to which the endpoint belongs.
  endpoint.region
    string    Region to which the endpoint belongs.
  endpoint.url
    string    Endpoint URL.
  endpoint.enabled
    boolean    Enabling status of the endpoint.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint": {
    "enabled": true,
    "id": "0046cca357c94165b7a10ec2c01bdf60",
    "interface": "public",
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.myhuaweicloud.com/v3/endpoints/0046cca357c94165b7a10ec2c01bdf60"
    },
    "region": "cn-southwest-2",
    "region_id": "cn-southwest-2",
    "service_id": "3e93d3eb20b34bfbbdcc81a79c1c3045",
    "url": "https://ims.cn-southwest-2.myhuaweicloud.com"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
