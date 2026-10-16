# CreateTrackerConfig

This API is used to create or modify the resource recorder. Only one resource recorder can exist.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --agency_name
    required    string    body    Specifies the IAM agency name.
  --selector.all_supported
    required    boolean    body    Specifies whether to select all supported resources.
  --selector.resource_types.[N]
    required    array<string>    body    Specifies the resource type list.
  --channel.obs.bucket_name
    optional    string    body    Specifies the OBS bucket name.
  --channel.obs.bucket_prefix
    optional    string    body    OBS bucket prefix.
  --channel.obs.region_id
    optional    string    body    Specifies the region ID.
  --channel.smn.project_id
    optional    string    body    Specifies the project ID of the user.
  --channel.smn.region_id
    optional    string    body    Specifies the region ID of the SMN topic.
  --channel.smn.topic_urn
    optional    string    body    Specifies the SMN topic URN.
  --retention_period_in_days
    optional    integer    body    Days to store historical information
```

## Examples

1. Run `hcloud Config CreateTrackerConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateTrackerConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_name": "value",
    "channel": {
      "obs": {
        "bucket_name": "value",
        "bucket_prefix": "value",
        "region_id": "value"
      },
      "smn": {
        "project_id": "value",
        "region_id": "value",
        "topic_urn": "value"
      }
    },
    "retention_period_in_days": 1,
    "selector": {
      "all_supported": true,
      "resource_types": [
        {}
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config CreateTrackerConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
