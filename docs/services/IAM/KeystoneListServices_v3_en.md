# KeystoneListServices

This API is used to list all services.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --type
    optional    string    query    Service type.
```

## Examples

```bash
hcloud IAM KeystoneListServices/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  services.[N].name
    string    Service name.
  services.[N].description
    string    Description of the service.
  services.[N].links.self
    string    Resource link.
  services.[N].links.previous
    string    Previous resource link.
  services.[N].links.next
    string    Next resource link.
  services.[N].id
    string    Service ID.
  services.[N].type
    string    Service type.
  services.[N].enabled
    boolean    Enabling status of the service.
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/services"
  },
  "services": [
    {
      "enabled": true,
      "id": "1842ae22353d45a39a1eb89c22f0fe50",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/services/1842ae22353d45a39a1eb89c22f0fe50"
      },
      "name": "keystone",
      "type": "identity"
    },
    {
      "enabled": true,
      "id": "6cf6e23e00dd49beb13313b024aec598",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/services/6cf6e23e00dd49beb13313b024aec598"
      },
      "name": "iam",
      "type": "identity"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
