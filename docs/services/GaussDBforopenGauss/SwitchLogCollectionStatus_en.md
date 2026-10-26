# SwitchLogCollectionStatus

This API is used to enable or disable database error log collection.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/error-log/switch/{{status}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --status
    required    string    path    **Definition**:
    Collection status.
    **Constraints**:
    N/A
    **Range**:
    - ON：enabled.
    - OFF：disabled.
    **efault Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss SwitchLogCollectionStatus --cli-profile=profileName --project_id=value --instance_id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
