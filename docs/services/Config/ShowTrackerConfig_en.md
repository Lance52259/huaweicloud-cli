# ShowTrackerConfig

This API is used to query details about the resource recorder.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud Config ShowTrackerConfig --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "rms_tracker_agency",
  "channel": {
    "obs": {
      "bucket_name": "rmtest",
      "region_id": "cn-north-7"
    },
    "smn": {
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "region_id": "cn-north-7",
      "topic_urn": "urn:smn:cn-north-7:059b5e0a2500d5552fa1c00adada8c06:agencytest"
    }
  },
  "domain_id": "string",
  "frozen_status": null,
  "selector": {
    "all_supported": true,
    "resource_types": []
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
