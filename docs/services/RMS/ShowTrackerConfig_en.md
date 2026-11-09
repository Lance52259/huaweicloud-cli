# ShowTrackerConfig

This API is used to query details about the resource recorder.

- Service: RMS (RMS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud RMS ShowTrackerConfig --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  channel.smn.region_id
    string    Specifies the region ID.
  channel.smn.project_id
    string    Specifies the project ID.
  channel.smn.topic_urn
    string    Specifies the SMN topic URN.
  channel.obs.bucket_name
    string    Specifies the OBS bucket name.
  channel.obs.region_id
    string    Specifies the region ID.
  selector.all_supported
    boolean    Specifies whether to select all supported resources.
  selector.resource_types.[N]
    array<string>    Specifies the resource type.
  agency_name
    string    Specifies the IAM agency name.
```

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
