# CopyConfiguration

This API is used to replicate a parameter template.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/{{config_id}}/copy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Definition**
    Parameter template ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Name of a parameter template generated after replication
    **Constraints**
    N/A
    **Range**
    The name can contain a maximum of 64 characters and can contain only uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), and periods (.).
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Parameter template description
    **Constraints**
    N/A
    **Range**
    The description can contain a maximum of 256 characters except special characters >!<"&'= The value is left blank by default.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL CopyConfiguration --cli-profile=profileName --project_id=value --config_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "config_id": "7b4e07852bd54016906e89461b3182cdpr06"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
