# CreateTrackerConfig

This API is used to create or modify the resource recorder. Only one resource recorder can exist.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/tracker-config`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --agency_name
    required    string    body    Specifies the IAM agency name.
  --selector.all_supported
    required    boolean    body    Specifies whether to select all supported resources.
  --selector.resource_types.[N]
    required    array<string>    body    Specifies the resource type.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CreateTrackerConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateTrackerConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "channel": {
      "obs": {
        "bucket_name": "string",
        "bucket_prefix": "string",
        "region_id": "string"
      },
      "smn": {
        "project_id": "string",
        "region_id": "string",
        "topic_urn": "string"
      }
    },
    "retention_period_in_days": 0,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CreateTrackerConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
