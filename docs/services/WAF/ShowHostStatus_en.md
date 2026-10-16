# ShowHostStatus

This API is used to query the status of a protected domain name.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/instance/{{host_id}}/host-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Domain ID. You can call the **ListCompositeHosts** API to obtain IDs of all protected domain names.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF ShowHostStatus --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**
    Domain name.
    **Range**
    N/A
  status
    string    **Definition**
    Protection status of a domain name.
    **Range**
    - **enabled**: The domain name is under WAF protection. WAF detects attacks based on the configured policy.
    - **disabled**: The domain name is not protected by WAF. WAF only forwards requests for the domain name but does not detect attacks.
    - **bypassed**: Requests are directly sent to the backend servers without passing through WAF.
  waf_instance_id
    string    **Definition**
    Domain name ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "www.testfb18cc.com",
  "status": "enabled",
  "waf_instance_id": "4e8dd71144a54f6f840b8ecf8a1ecbb3"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
