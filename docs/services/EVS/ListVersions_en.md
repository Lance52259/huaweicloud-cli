# ListVersions

This API is used to query information of API versions.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud EVS ListVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 300)

```json
{
  "versions": [
    {
      "id": "v1.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v1",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2014-06-28T12:20:21Z",
      "version": ""
    },
    {
      "id": "v2.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v2",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2014-06-28T12:20:21Z",
      "version": ""
    },
    {
      "id": "v3.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v3",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "3.0",
      "status": "CURRENT",
      "updated": "2016-02-08T12:20:21Z",
      "version": "3.0"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "string",
    "message": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
