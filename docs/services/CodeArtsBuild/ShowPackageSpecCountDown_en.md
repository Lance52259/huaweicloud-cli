# ShowPackageSpecCountDown

This API is used to obtain expiration details of a package.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v2/resource/countdown`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --reminder_day
    required    string    body    **Definition**: 
    Reminder date.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
    **Default Value**: 
    N/A.
  --resource_id
    required    string    body    **Definition**: 
    Resource ID.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
    **Default Value**: 
    N/A.
  --service_type
    required    string    body    **Definition**: 
    Service type.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
    **Default Value**: 
    N/A.
```

## Examples

```bash
hcloud CodeArtsBuild ShowPackageSpecCountDown --cli-profile=profileName --reminder_day=value --resource_id=value --service_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**: 
    API response status.
    **Range**:
    ● success: The API call is successful.
    ● fail: The API call failed.
  error
    object    Error.
  result.[N].service_type
    string    Service type.
  result.[N].resource_id
    string    Resource ID.
  result.[N].resource_name
    string    Resource name.
  result.[N].resource_type
    string    Resource type.
  result.[N].resource_spec_code
    string    Resource specification.
  result.[N].tips.summary.status
    integer    Status.
  result.[N].tips.summary.next_action
    integer    Next active day.
  result.[N].tips.summary.next_action_remain_day
    integer    The time left in the upcoming active day.
  result.[N].tips.summary.next_action_url
    string    Name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": [
    {
      "resource_id": "cf5d89cf3c6c4c53a1e92897ccc88012",
      "resource_name": "CodeArts Build Parallel (X86, 2U8G)",
      "resource_spec_code": "devcloud.cloudbuild.cbhost.x86.2u8g",
      "resource_type": "hws.resource.type.dev.codeci",
      "service_type": null,
      "tips": {
        "summary": {
          "next_action": 0,
          "next_action_remain_day": 18,
          "next_action_url": "https://account.huawei.com/usercenter/",
          "status": 2
        }
      }
    }
  ],
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
