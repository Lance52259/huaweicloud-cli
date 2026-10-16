# AssociateAppsForAppQuota

This API is used to bind a credential quota with credentials.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-quotas/{{app_quota_id}}/binding-apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_quota_id
    required    string    path    Credential Quota ID
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --app_ids.[N]
    required    array<string>    body    Credential ID List.
```

## Examples

1. Run `hcloud APIG AssociateAppsForAppQuota/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG AssociateAppsForAppQuota/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_ids": [
      {}
    ]
  },
  "path": {
    "app_quota_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG AssociateAppsForAppQuota/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "applies": [
    {
      "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "app_quota_id": "c900c5612dbe451bb43cbcc49cfaf2f3",
      "bound_time": "2020-09-19T07:43:11.948178051Z"
    }
  ]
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
  "error_code": "APIG.3093",
  "error_msg": "The App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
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
