# ShowVersions

- Description: This API is used to query the API version list.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud KMS ShowVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    Version number, for example, **v1.0**.
  versions.[N].links.[N].href
    string    API URL.
  versions.[N].links.[N].rel
    string    The default value is **self**.
  versions.[N].version
    string    If the APIs of this version support microversions, the supported maximum microversion is returned. If microversions are not supported, an empty string is returned.
  versions.[N].status
    string    Version status. It can be:
     - CURRENT: widely used version
     - SUPPORTED: earlier version which is still supported
     - DEPRECATED: deprecated version which may be deleted later
  versions.[N].updated
    string    Coordinated Universal time (UTC) time when the version was released. For example, the value is **2014-06-28T12:20:21Z** for v1.
  versions.[N].min_version
    string    If the APIs of this version support microversions, the supported minimum microversion is returned. If microversions are not supported, an empty string is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": "v1.0",
    "links": [
      {
        "href": "https://kms.region_id.domain.com/v1.0/",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2016-10-29T02:00:00Z",
    "version": ""
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
