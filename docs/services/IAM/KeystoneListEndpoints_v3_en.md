# KeystoneListEndpoints

This API is used to list all endpoints. An endpoint provides an entry to a specific service.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/endpoints`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --interface
    optional    string    query    Plane to which the endpoint belongs. The value can be public, internal, or admin. public: Available to users on public networks. internal: Available to users on internal networks. admin: Available to administrators on secure networks.
  --service_id
    optional    string    query    Service ID.
```

## Examples

```bash
hcloud IAM KeystoneListEndpoints/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  endpoints.[N].service_id
    string    ID of the service to which the endpoint belongs.
  endpoints.[N].region_id
    string    ID of the region to which the endpoint belongs.
  endpoints.[N].links.self
    string    Resource link.
  endpoints.[N].links.previous
    string    Previous resource link.
  endpoints.[N].links.next
    string    Next resource link.
  endpoints.[N].id
    string    Endpoint ID.
  endpoints.[N].interface
    string    Plane to which the endpoint belongs.
  endpoints.[N].region
    string    Region to which the endpoint belongs.
  endpoints.[N].url
    string    Endpoint URL.
  endpoints.[N].enabled
    boolean    Enabling status of the endpoint.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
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
    },
    {
      "enabled": true,
      "id": "00d546d4823e452491407284ab26612c",
      "interface": "public",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/endpoints/00d546d4823e452491407284ab26612c"
      },
      "region": "cn-north-1",
      "region_id": "cn-north-1",
      "service_id": "5186586acd38461d84b3dbf9f02e33ae",
      "url": "https://ges.cn-north-1.myhuaweicloud.com/v1.0/$(tenant_id)s"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/endpoints"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
