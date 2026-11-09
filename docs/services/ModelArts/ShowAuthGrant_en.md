# ShowAuthGrant

This API is used to query whether the delegated authorization of ModelArts has been enabled. This API is applicable to the following scenarios: When you need to check whether ModelArts delegated authorization has been enabled for subsequent operations (such as model training and deployment), you can use this API to query the current authorization status. The prerequisite for using this interface is that the user has logged in to the system and has the corresponding query permission. The query result returns the current status of the delegation authorization (enabled or disabled). If the user does not have the query permission or the service is abnormal, the interface returns the corresponding error information.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/auth/grant`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowAuthGrant --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_name
    string    **Parameter Explanation**: Service name.
    **Value Range**: Not applicable.
  status
    boolean    **Parameter Explanation**: Authorization status. `true` indicates that authorization has been granted, while `false` indicates that authorization has not been granted.
    **Value Range**:
        - `true`: Authorization has been granted.
        - `false`: Authorization has not been granted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "service_name": "ModelArts",
  "status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
