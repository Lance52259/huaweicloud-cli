# KeystoneShowSecurityComplianceByOption

This API is used to query the password strength policy, including the regular expression and description, of a specified account based on specified conditions.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/domains/{{domain_id}}/config/security_compliance/{{option}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --option
    required    string    path    Query condition. It can be password_regex or password_regex_description.
    
     password_regex indicates the regular expression of the password strength policy, and password_regex_description indicates the description of the password strength policy.
```

## Examples

```bash
hcloud IAM KeystoneShowSecurityComplianceByOption/v3 --cli-profile=profileName --domain_id=value --option=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config.password_regex
    string    Regular expression of the password strength policy. (This parameter is returned if option is set to password_regex.)
  config.password_regex_description
    string    Description of the password strength policy. (This parameter is returned if option is set to password_regex_description.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config": {
    "password_regex": "^(?![A-Z]*$)(?![a-z]*$)(?![\\d]*$)(?![^\\W]*$)\\S{6,32}$"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
