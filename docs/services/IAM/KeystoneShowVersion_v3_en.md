# KeystoneShowVersion

This API is used to obtain the information about Keystone API 3.0.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneShowVersion/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.status
    string    Version status.
  version.updated
    string    Time when the API was last updated.
  version.links.[N].rel
    string    Link type. self: Versioned link to a resource. bookmark: Permanent link to a resource. alternate: Alternate link to a resource.
  version.links.[N].href
    string    Resource link.
  version.id
    string    Version number, for example, v3.6.
  version.media-types.[N].type
    string    Media type.
  version.media-types.[N].base
    string    Basic data type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v3.6",
    "links": [
      {
        "href": "https://iam.myhuaweicloud.com/v3/",
        "rel": "self"
      }
    ],
    "media-types": [
      {
        "base": "application/json",
        "type": "application/vnd.openstack.identity-v3+json"
      }
    ],
    "status": "stable",
    "updated": "2016-04-04T00:00:00Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
