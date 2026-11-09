# CreateListener

This API is used to add a listener to a specific load balancer.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --listener.loadbalancer_id
    required    string    body    Specifies the ID of the load balancer to which the listener is added.
  --listener.protocol
    required    string    body    Specifies the protocol used by the listener.
  --listener.protocol_port
    required    integer    body    Specifies the port used by the listener. If the protocol used by the listener is UDP, the port number cannot be **4789**.
  --listener.admin_state_up
    optional    boolean    body    Specifies the administrative status of the listener. This parameter can only be set to **true**, and will not take effect.
  --listener.client_ca_tls_container_ref
    optional    string    body    Specifies the ID of the CA certificate used by the listener.
  --listener.connection_limit
    optional    integer    body    Specifies the maximum number of connections. This parameter is reserved. The default value is **–1**.
  --listener.default_pool_id
    optional    string    body    Specifies the ID of the default backend server group. If there is no matched forwarding policy, requests will be routed to the default backend server. If the value is **null**, the listener has no default backend server group.
  --listener.default_tls_container_ref
    optional    string    body    Specifies the ID of the server certificate used by the listener. This parameter is mandatory when **protocol** is set to **TERMINATED_HTTPS**.
  --listener.description
    optional    string    body    Specifies supplementary information about the listener.
  --listener.http2_enable
    optional    boolean    body    Specifies whether to enable HTTP/2. This parameter is valid only when the protocol is **TERMINATED_HTTPS**.
  --listener.insert_headers.X-Forwarded-ELB-IP
    optional    boolean    body    Specifies whether to transparently transmit the load balancer EIP to backend servers.
  --listener.insert_headers.X-Forwarded-Host
    optional    boolean    body    If **X-Forwarded-Host** is set to **true**, **X-Forwarded-Host** in the request header can be set to **Host** in the request header and then sent to backend servers.
  --listener.name
    optional    string    body    Specifies the name of the listener.
  --listener.protection_reason
    optional    string    body    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
  --listener.protection_status
    optional    string    body    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  --listener.sni_container_refs.[N]
    optional    array<string>    body    Specifies the IDs of SNI certificates (server certificates with domain names) used by the listener.
    If this parameter is left blank, the SNI feature is disabled. Up to 50 SNI certificates are supported.
  --listener.tenant_id
    optional    string    body    Specifies the ID of the project where the listener is used.
  --listener.tls_ciphers_policy
    optional    string    body    Specifies the security policy used by the listener. This parameter is valid only when the listener protocol is set to **TERMINATED_HTTPS**.
    
    The value can be **tls-1-0**, **tls-1-1**, **tls-1-2**, or **tls-1-2-strict**, and the default value is **tls-1-0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateListener/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateListener/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "listener": {
      "admin_state_up": true,
      "client_ca_tls_container_ref": "string",
      "connection_limit": 0,
      "default_pool_id": "string",
      "default_tls_container_ref": "string",
      "description": "string",
      "http2_enable": true,
      "insert_headers": {
        "X-Forwarded-ELB-IP": true,
        "X-Forwarded-Host": true
      },
      "loadbalancer_id": "string",
      "name": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "protocol": "UDP",
      "protocol_port": 0,
      "sni_container_refs": [
        {}
      ],
      "tenant_id": "string",
      "tls_ciphers_policy": "tls-1-0"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateListener/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "listener": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": null,
    "connection_limit": -1,
    "created_at": "2019-03-06T04:00:07",
    "default_pool_id": null,
    "default_tls_container_ref": null,
    "description": "",
    "http2_enable": false,
    "id": "7f941f5c-80dc-43ac-8dfd-976fab49fa7a",
    "insert_headers": {
      "X-Forwarded-ELB-IP": true
    },
    "loadbalancers": [
      {
        "id": "0416b6f1-877f-4a51-987e-978b3f084253"
      }
    ],
    "name": "listener-test",
    "project_id": "601240b9c5c94059b63d484c92cfe308",
    "protection_reason": null,
    "protection_status": null,
    "protocol": "TCP",
    "protocol_port": 81,
    "sni_container_refs": [],
    "tags": [],
    "tenant_id": "601240b9c5c94059b63d484c92cfe308",
    "updated_at": "2019-03-06T04:00:07"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
