# ShowListener

This API is used to query details of a listener using its ID.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/listeners/{{listener_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --listener_id
    required    string    path    Specifies the listener ID.
```

## Examples

```bash
hcloud ELB ShowListener/v2 --cli-profile=profileName --project_id=value --listener_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  listener.id
    string    Specifies the listener ID.
  listener.tenant_id
    string    Specifies the ID of the project where the listener is used.
  listener.name
    string    Specifies the name of the listener.
  listener.description
    string    Specifies supplementary information about the listener.
  listener.admin_state_up
    boolean    Specifies the administrative status of the listener. This parameter can only be set to **true**, and will not take effect.
  listener.loadbalancers.[N].id
    string    Specifies the resource ID.
  listener.connection_limit
    integer    Specifies the maximum number of connections. This parameter is reserved. The default value is **–1**.
  listener.http2_enable
    boolean    Specifies whether to enable HTTP/2. This parameter is valid only when the listener protocol is **TERMINATED_HTTPS**.
  listener.protocol
    string    Specifies the protocol used by the listener.
  listener.protocol_port
    integer    Specifies the port used by the listener.
  listener.default_pool_id
    string    Specifies the ID of the default backend server group. If there is no matched forwarding policy, requests will be routed to the default backend server.
  listener.default_tls_container_ref
    string    Specifies the ID of the server certificate used by the listener.
  listener.client_ca_tls_container_ref
    string    Specifies the ID of the CA certificate used by the listener.
  listener.sni_container_refs.[N]
    array<string>    Specifies the IDs of SNI certificates (server certificates with domain names) used by the listener.
  listener.tags.[N]
    array<string>    Specifies the listener tag.
  listener.created_at
    string    Specifies the time when the listener was created.
  listener.updated_at
    string    Specifies the time when the listener was updated.
  listener.insert_headers.X-Forwarded-ELB-IP
    boolean    Specifies whether to transparently transmit the load balancer EIP to backend servers.
  listener.insert_headers.X-Forwarded-Host
    boolean    If **X-Forwarded-Host** is set to **true**, **X-Forwarded-Host** in the request header can be set to **Host** in the request header and then sent to backend servers.
  listener.project_id
    string    Specifies the ID of the project where the listener is used.
  listener.tls_ciphers_policy
    string    Specifies the security policy used by the listener. This parameter is valid only when the listener protocol is set to **TERMINATED_HTTPS**.
    
    The value can be **tls-1-0**, **tls-1-1**, **tls-1-2**, or **tls-1-2-strict**, and the default value is **tls-1-0**.
  listener.protection_status
    string    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  listener.protection_reason
    string    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "listener": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": null,
    "connection_limit": -1,
    "created_at": "2018-07-25T01:54:13",
    "default_pool_id": "b7e53dbd-62ab-4505-a280-5c066078a5c9",
    "default_tls_container_ref": null,
    "description": "",
    "http2_enable": false,
    "id": "09e64049-2ab0-4763-a8c5-f4207875dc3e",
    "insert_headers": {
      "X-Forwarded-ELB-IP": true
    },
    "loadbalancers": [
      {
        "id": "3d77894d-2ffe-4411-ac0a-0d57689779b8"
      }
    ],
    "name": "listener-2",
    "project_id": "1867112d054b427e808cc6096d8193a1",
    "protection_reason": null,
    "protection_status": null,
    "protocol": "TCP",
    "protocol_port": 8000,
    "sni_container_refs": [],
    "tags": [],
    "tenant_id": "1867112d054b427e808cc6096d8193a1",
    "updated_at": "2018-07-25T01:54:14"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
