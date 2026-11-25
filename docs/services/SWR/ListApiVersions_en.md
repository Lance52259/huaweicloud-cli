# ListApiVersions

Querying All API Versions

- Service: SWR (SWR)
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
hcloud SWR ListApiVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Version ID
  versions.[N].links.href
    string    Link
  versions.[N].links.rel
    string    Description
  versions.[N].version
    string    If microversions are supported, set this parameter to the maximum microversion supported. Otherwise, leave this parameter empty.
  versions.[N].status
    string    Version status. Possible values are as follows:
    
    CURRENT: The version is the primary version.
    
    SUPPORTED: The version is an earlier version, but it is still supported.
    
    DEPRECATED: indicates a deprecated version that may be deleted later.
  versions.[N].updated
    string    The version release time in UTC. For example, the release time of v1 is 2014-06-28T12:20:21Z.
  versions.[N].min_version
    string    If microversions are supported, set this parameter to the minimum microversion supported. The value is 2.0 for the current version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v2",
      "links": {
        "href": "https://swr-api.xxxx.myhuaweicloud.com/v2/",
        "rel": "self"
      },
      "min_version": "2.0",
      "status": "CURRENT",
      "updated": "2020-07-09T00:00:00Z",
      "version": "2.26"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
