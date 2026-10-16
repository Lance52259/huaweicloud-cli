# KeystoneShowCatalog

This API is used to query the service catalog corresponding to X-Auth-Token contained in the request.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/auth/catalog`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneShowCatalog/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  catalog.[N].endpoints.[N].id
    string    Endpoint ID.
  catalog.[N].endpoints.[N].interface
    string    Plane to which the endpoint belongs. The value is public.
  catalog.[N].endpoints.[N].region
    string    Region to which the endpoint belongs.
  catalog.[N].endpoints.[N].region_id
    string    ID of the region to which the endpoint belongs.
  catalog.[N].endpoints.[N].url
    string    Endpoint URL.
  catalog.[N].id
    string    Service ID.
  catalog.[N].name
    string    Service name.
  catalog.[N].type
    string    Service type.
  links.self
    string    Resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalog": [
    {
      "endpoints": [
        {
          "id": "33e1cbdd86d34e89a63cf8ad16a5f49f",
          "interface": "public",
          "region": "*",
          "region_id": "*",
          "url": "https://iam.myhuaweicloud.com/v3.0"
        }
      ],
      "id": "100a6a3477f1495286579b819d399e36",
      "name": "iam",
      "type": "iam"
    },
    {
      "endpoints": [
        {
          "id": "6c91faa9890f40b397542561e3d87444",
          "interface": "public",
          "region": "*",
          "region_id": "*",
          "url": "https://cbc.ap-southeast-1.myhuaweicloud.com/v1.0"
        }
      ],
      "id": "ad7396ee0eea4281a180c4230641b72f",
      "name": "bss-intlv1",
      "type": "bss-intlv1"
    }
  ],
  "links": {
    "self": "https://iam.myhuaweicloud.com/v3/auth/catalog"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
