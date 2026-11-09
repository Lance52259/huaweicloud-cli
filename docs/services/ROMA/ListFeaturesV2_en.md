# ListFeaturesV2

This API is used to query the features of an instance. If an instance does not support the features listed in the following table, contact technical support to upgrade the instance.

 For details about the supported features and feature configuration, see Appendix > APIC Features Supported by Instances.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/features`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
```

## Examples

```bash
hcloud ROMA ListFeaturesV2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  features.[N].config
    string    Parameter configuration.
  features.[N].enable
    boolean    Indicates whether to enable the feature.
  features.[N].id
    string    Feature ID.
  features.[N].instance_id
    string    Instance ID.
  features.[N].name
    string    Feature name.
  features.[N].update_time
    string    Feature update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "features": [
    {
      "config": "on",
      "enable": true,
      "id": "db9a9260cd3e4a16a9b5747a65d3ffaa",
      "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
      "name": "app_api_key",
      "update_time": "2020-08-24T01:17:31.041984Z"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620e"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
