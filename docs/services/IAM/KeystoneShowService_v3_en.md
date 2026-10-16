# KeystoneShowService

This API is used to query the details of a service.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/services/{{service_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service_id
    required    string    path    ID of the service to be queried.
```

## Examples

```bash
hcloud IAM KeystoneShowService/v3 --cli-profile=profileName --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  service.name
    string    Service name.
  service.description
    string    Description of the service.
  service.links.self
    string    Resource link.
  service.links.previous
    string    Previous resource link.
  service.links.next
    string    Next resource link.
  service.id
    string    Service ID.
  service.type
    string    Service type.
  service.enabled
    boolean    Enabling status of the service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "service": {
    "enabled": true,
    "id": "6cf6e23e00dd49beb13313b024aec598",
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.myhuaweicloud.com/v3/services/6cf6e23e00dd49beb13313b024aec598"
    },
    "name": "iam",
    "type": "identity"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
