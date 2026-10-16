# ShowSaasInstance

Querying Details About a SaaS Resource Instance

- Service: Marketplace (Marketplace)
- API Version: v1
- Request: `POST /api/mkp-openapi-public/global/v1/saas-instance/query`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    body    Resource ID.
```

## Examples

```bash
hcloud Marketplace ShowSaasInstance --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Return code.
  error_msg
    string    Return message.
  data.resource_id
    string    Resource ID.
  data.instance_id
    string    Instance ID.
  data.app_info.front_end_url
    string    Frontend URL, which is the website address that can be accessed by the customer after purchase.
  data.app_info.admin_url
    string    Management URL, which is the management backend address that can be accessed by the customer after purchase.
  data.app_info.user_name
    string    Administrator account.
  data.app_info.password
    string    Initial password of the administrator account.
  data.app_info.memo
    string    Remarks.
  data.app_info.extend_params
    string    Extended parameters, which are key-value pairs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
