# ListListeners

This API is used to query listeners. Filter query and pagination query are supported. You can query listeners by ID, protocol, port number, and backend server's IP address.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Specifies the administrative status of the listener. This parameter is reserved, and the default value is **true**.
  --client_ca_tls_container_ref
    optional    string    query    Specifies the ID of the CA certificate used by the listener.
  --connection_limit
    optional    integer    query    Specifies the maximum number of connections.
  --default_pool_id
    optional    string    query    Specifies the ID of the default backend server group.
  --default_tls_container_ref
    optional    string    query    Specifies the ID of the server certificate used by the listener.
  --description
    optional    string    query    Specifies supplementary information about the listener.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID. 
    + **all_granted_eps**: Resources in all enterprise projects are queried. 
    + **0**: resources in the default or specific enterprise project are queried.
  --http2_enable
    optional    boolean    query    Specifies whether to enable HTTP/2. The value can be **true** or **false**. **true**: enabled **false**: disabled
  --id
    optional    string    query    Specifies the listener ID.
  --limit
    optional    integer    query    Specifies the number of listeners on each page.
  --loadbalancer_id
    optional    string    query    Specifies the ID of the load balancer to which the listener is added.
  --marker
    optional    string    query    Specifies the ID of the listener from which pagination query starts, that is, the ID of the last listener on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --name
    optional    string    query    Specifies the name of the listener.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --protocol
    optional    string    query    Specifies the protocol used by the listener. The value can be **TCP**, **HTTP**, **UDP**, or **TERMINATED_HTTPS**.
  --protocol_port
    optional    integer    query    Specifies the port used by the listener.
  --tls_ciphers_policy
    optional    string    query    Specifies the security policy used by the listener. This parameter is valid only when the listener protocol is set to **TERMINATED_HTTPS**. The value can be **tls-1-0**, **tls-1-1**, **tls-1-2**, or **tls-1-2-strict**, and the default value is **tls-1-0**.
  --tls_container_id
    optional    string    query    Specifies the listener associated with the certificate.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListListeners/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListListeners/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": "value",
    "connection_limit": 1,
    "default_pool_id": "value",
    "default_tls_container_ref": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "http2_enable": true,
    "id": "value",
    "limit": 1,
    "loadbalancer_id": "value",
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "protocol": "value",
    "protocol_port": 1,
    "tls_ciphers_policy": "value",
    "tls_container_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListListeners/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  listeners.[N].id
    string    Specifies the listener ID.
  listeners.[N].tenant_id
    string    Specifies the ID of the project where the listener is used.
  listeners.[N].name
    string    Specifies the name of the listener.
  listeners.[N].description
    string    Specifies supplementary information about the listener.
  listeners.[N].admin_state_up
    boolean    Specifies the administrative status of the listener. This parameter can only be set to **true**, and will not take effect.
  listeners.[N].loadbalancers.[N].id
    string    Specifies the resource ID.
  listeners.[N].connection_limit
    integer    Specifies the maximum number of connections. This parameter is reserved. The default value is **–1**.
  listeners.[N].http2_enable
    boolean    Specifies whether to enable HTTP/2. This parameter is valid only when the listener protocol is **TERMINATED_HTTPS**.
  listeners.[N].protocol
    string    Specifies the protocol used by the listener.
  listeners.[N].protocol_port
    integer    Specifies the port used by the listener.
  listeners.[N].default_pool_id
    string    Specifies the ID of the default backend server group. If there is no matched forwarding policy, requests will be routed to the default backend server.
  listeners.[N].default_tls_container_ref
    string    Specifies the ID of the server certificate used by the listener.
  listeners.[N].client_ca_tls_container_ref
    string    Specifies the ID of the CA certificate used by the listener.
  listeners.[N].sni_container_refs.[N]
    array<string>    Specifies the IDs of SNI certificates (server certificates with domain names) used by the listener.
  listeners.[N].tags.[N]
    array<string>    Specifies the listener tag.
  listeners.[N].created_at
    string    Specifies the time when the listener was created.
  listeners.[N].updated_at
    string    Specifies the time when the listener was updated.
  listeners.[N].insert_headers.X-Forwarded-ELB-IP
    boolean    Specifies whether to transparently transmit the load balancer EIP to backend servers.
  listeners.[N].insert_headers.X-Forwarded-Host
    boolean    If **X-Forwarded-Host** is set to **true**, **X-Forwarded-Host** in the request header can be set to **Host** in the request header and then sent to backend servers.
  listeners.[N].project_id
    string    Specifies the ID of the project where the listener is used.
  listeners.[N].tls_ciphers_policy
    string    Specifies the security policy used by the listener. This parameter is valid only when the listener protocol is set to **TERMINATED_HTTPS**.
    
    The value can be **tls-1-0**, **tls-1-1**, **tls-1-2**, or **tls-1-2-strict**, and the default value is **tls-1-0**.
  listeners.[N].protection_status
    string    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  listeners.[N].protection_reason
    string    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "listeners": [
    {
      "admin_state_up": true,
      "client_ca_tls_container_ref": null,
      "connection_limit": -1,
      "created_at": "2018-11-29T13:56:21",
      "default_pool_id": "2f6895be-019b-4c82-9b53-c4a2ac009e20",
      "default_tls_container_ref": null,
      "description": "",
      "http2_enable": false,
      "id": "5c63d176-444f-4c75-9cfe-bcb8a05a845c",
      "insert_headers": null,
      "loadbalancers": [
        {
          "id": "c1127125-64a9-4394-a08a-ef3be8f7ef9c"
        }
      ],
      "name": "listener-tvp8",
      "project_id": "601240b9c5c94059b63d484c92cfe308",
      "protection_reason": null,
      "protection_status": null,
      "protocol": "UDP",
      "protocol_port": 64809,
      "sni_container_refs": [],
      "tags": [],
      "tenant_id": "601240b9c5c94059b63d484c92cfe308",
      "updated_at": "2018-11-29T13:56:22"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
