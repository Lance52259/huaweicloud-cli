# ShowApiVersion

Query a specified API version.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /{{api_version}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --api_version
    required    string    path    API version
```

## Examples

```bash
hcloud SWR ShowApiVersion --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  version.id
    string    Version ID
  version.links.href
    string    Link
  version.links.rel
    string    Description
  version.version
    string    If microversions are supported, set this parameter to the maximum microversion supported. Otherwise, leave this parameter empty.
  version.status
    string    Version status. Possible values are as follows:
    
    CURRENT: The version is the primary version.
    
    SUPPORTED: The version is an earlier version, but it is still supported.
    
    DEPRECATED: indicates a deprecated version that may be deleted later.
  version.updated
    string    The version release time in UTC. For example, the release time of v1 is 2014-06-28T12:20:21Z.
  version.min_version
    string    If microversions are supported, set this parameter to the minimum microversion supported. The value is 2.0 for the current version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "id": "v2",
    "links": {
      "href": "https://swr-api.xxxx.myhuaweicloud.com/v2/",
      "rel": "self"
    },
    "min_version": "2.0",
    "status": "CURRENT",
    "updated": "2017-12-09T00:00:00Z",
    "version": "2.26"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
