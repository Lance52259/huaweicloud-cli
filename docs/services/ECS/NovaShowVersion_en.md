# NovaShowVersion

This API is used to query the information of a specified version.

To support function extension, Nova APIs can be distinguished by version. There are two types of versions:

- Major version: Independent URL
- Microversion: Used by the HTTP request header X-OpenStack-Nova-API-Version. Since version 2.27, the new microversion header OpenStack-API-Version has been supported.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /{{api_version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    Specifies an API version, such as V2.
```

## Examples

```bash
hcloud ECS NovaShowVersion --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    Specifies the version ID.
  version.links.[N].href
    string    Specifies the links of the corresponding resources.
  version.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  version.media-types.[N].base
    string    Specifies the basic type.
  version.media-types.[N].type
    string    Specifies the media type.
  version.min_version
    string    Specifies the microversion. If the APIs of this version support microversions, set this parameter to the supported minimum microversion.
    If the microversion is not supported, leave this parameter blank.
  version.status
    string    Specifies the API version status. Possible values are as follows:
    
    CURRENT: This is the preferred API version.
    SUPPORTED: This is the old API version that is still supported.
    DEPRECATED: This is the deprecated API version that will be removed.
  version.updated
    string    The value of this parameter varies by API version. If the API version is 2.0, the value is '2011-01-21T11:33:21Z'. If the API version is 2.1, the value is '2013-07-23T11:33:21Z'.
  version.version
    string    Specifies the microversion. If the APIs of this version support microversions, set this parameter to the supported maximum microversion.
    If the microversion is not supported, leave this parameter blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v2.1",
    "links": [
      {
        "href": "https://ecs.cn-north-1.myhuaweicloud.com/v2.1/",
        "rel": "self"
      },
      {
        "href": "http://docs.openstack.org/",
        "rel": "describedby",
        "type": "text/html"
      }
    ],
    "media-types": [
      {
        "base": "application/json",
        "type": "application/vnd.openstack.compute+json;version=2.1"
      }
    ],
    "min_version": "2.1",
    "status": "CURRENT",
    "updated": "2013-07-23T11:33:21Z",
    "version": "2.60"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
