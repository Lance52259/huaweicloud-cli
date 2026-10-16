# UpdateEsListener

This interface is used to update the cluster load balancer listener.

- Service: CSS (CSS)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners/{{listener_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be operated on.
  --listener_id
    required    string    path    Specify the ID of the listener to be operated on.
  --listener.default_tls_container_ref
    required    string    body    The server certificate ID used by the listener.
  --listener.client_ca_tls_container_ref
    optional    string    body    The CA certificate ID used by the listener. This parameter is mandatory if two-way authentication is updated.
  --type
    optional    string    body    Type: searchTool indicates modifying the Elasticsearch/Opensearch load balancer, viewTool indicates modifying the Kibana/Opensearch Dashboard load balancer, with the default being searchTool.
```

## Examples

1. Run `hcloud CSS UpdateEsListener/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateEsListener/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "listener": {
      "client_ca_tls_container_ref": "value",
      "default_tls_container_ref": "value"
    },
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "listener_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateEsListener/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  listener.protocol
    string    The listening protocol of the listener.
  listener.id
    string    Listener ID.
  listener.name
    string    The name of the listener.
  listener.protocol_port
    string    The front-end listening port of the listener.
  listener.default_tls_container_ref
    string    **Parameter Explanation**：
    The server certificate ID used by the listener.
    **Range of values**：
    Not involved。
  listener.client_ca_tls_container_ref
    string    **Parameter Explanation**：
    The ID of the CA certificate used by the listener.
    **Range of values**：
    Not involved。
  listener.ipgroup.ipgroup_id
    string    The ID of the access control group associated with the listener.
  listener.ipgroup.enable_ipgroup
    boolean    The status of the access control group.
  listener.ipgroup.type
    string    Type of access control group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
