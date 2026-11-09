# ListLandingZoneVersion

This API is used to list versions of the landing zone.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/landing-zone/version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ListLandingZoneVersion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].version
    string    Landing Zone version。
  [N].release_date
    string    The publish time of Landing Zone version。
  [N].release_notes
    string    The publish explanation Landing Zone version。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "release_date": "string",
      "release_notes": "string",
      "version": "string"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
