# ShowL7policy

This API is used to query details about a forwarding policy using its ID.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    Specifies the forwarding policy ID.
```

## Examples

```bash
hcloud ELB ShowL7policy/v2 --cli-profile=profileName --project_id=value --l7policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  l7policy.id
    string    Specifies the forwarding policy ID.
  l7policy.name
    string    Specifies the forwarding policy name.
  l7policy.rules.[N].id
    string    Specifies the resource ID.
  l7policy.action
    string    Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener. The value can be **REDIRECT_TO_POOL** or **REDIRECT_TO_LISTENER**.
  l7policy.provisioning_status
    string    Specifies the provisioning status of the health check. This parameter is reserved. The default value is **ACTIVE**.
  l7policy.tenant_id
    string    Specifies the ID of the project where the forwarding policy is used.
  l7policy.project_id
    string    Specifies the ID of the project where the forwarding policy is used.
  l7policy.admin_state_up
    boolean    Specifies the administrative status of the forwarding policy. This parameter is reserved. The default value is **true**.
  l7policy.description
    string    Specifies supplementary information about the forwarding policy.
  l7policy.listener_id
    string    Specifies the ID of the listener to which the forwarding policy is added.
  l7policy.redirect_pool_id
    string    Specifies the ID of the backend server group to which the requests are forwarded. This parameter is valid only when **action** is set to **REDIRECT_TO_POOL**.
  l7policy.redirect_listener_id
    string    Specifies the ID of the listener to which requests are forwarded. This parameter is valid only when **action** is set to **REDIRECT_TO_LISTENER**.
  l7policy.redirect_url
    string    Specifies the URL to which the request is forwarded. This parameter is not available yet.
  l7policy.position
    integer    Specifies the forwarding policy priority. The value ranges from **1** to **100**. This parameter is reserved.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "l7policy": {
    "action": "REDIRECT_TO_POOL",
    "admin_state_up": true,
    "description": "",
    "id": "5ae0e1e7-5f0f-47a1-b39f-5d4c428a1586",
    "listener_id": "26058b64-6185-4e06-874e-4bd68b7633d0",
    "name": "l7policy-garry-1",
    "position": 1,
    "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
    "provisioning_status": "ACTIVE",
    "redirect_listener_id": null,
    "redirect_pool_id": "431a03eb-81bb-408e-ae37-7ce19023692b",
    "redirect_url": null,
    "rules": [
      {
        "id": "67d8a8fa-b0dd-4bd4-a85b-671db19b2ef3"
      },
      {
        "id": "f02b3bca-69d2-4335-a3fa-a8054e996213"
      }
    ],
    "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
