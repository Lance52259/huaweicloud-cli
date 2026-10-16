# ListFeatures

This API is used to query the switch status and quota information of a specified feature of the current user. This API is used when you need to know whether a specific feature is enabled, check the quota limit, or monitor the used resources. Before using this API, ensure that you have logged in and have the query permission, and the specified feature must exist. After this API is called, the system returns the details, such as whether the feature is enabled, total quota, and used resources. If you do not have the required permission, the feature does not exist, or the system is abnormal, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/authoring/features/{{feature}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --feature
    required    string    path    **Definition**: Feature name.
    **Constraints**: N/A
    **Range**
    - **NOTEBOOK**: notebook instance explicitly created by you.
    
    **Default Value**: **NOTEBOOK**
```

## Examples

```bash
hcloud ModelArts ListFeatures --cli-profile=profileName --project_id=value --feature=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  enabled
    boolean    **Definition**: Feature switch.
    **Range**: Boolean
    - **true**: enable
    - **false**: disabled.
  id
    string    **Definition**: Feature ID.
    **Range**: N/A
  name
    string    **Definition**: Feature name.
    **Range**:
    - **NOTEBOOK**: notebook instance explicitly created by you.
  quota
    integer    **Definition**: Feature quota.
    **Range**: N/A
  used
    integer    **Definition**: Feature quota used.
    **Range**: N/A
  update_at
    integer    **Definition**: Time (UTC) when the instance was last updated, accurate to millisecond.
    **Range**: N/A
  user_id
    string    **Definition**: User ID.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1597119549430,
  "enabled": true,
  "id": "432hkjk3424kh432nb432km543m423m32",
  "name": "NOTEBOOK",
  "quota": 1000,
  "update_at": 1735818559236,
  "used": 300,
  "user_id": "43278947598432457983257243532"
}
```
### Error response example (HTTP 401)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
