# CreateElbListener

This interface is used for configuring the ES listener.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID of the cluster whose name is to be changed.
  --protocol
    required    string    body    Protocol type, supports HTTP and HTTPS
  --protocol_port
    required    integer    body    Port.
  --ca_cert_id
    optional    string    body    CA certificate ID. This field is mandatory when the protocol is HTTPS and two-way authentication is required.
  --server_cert_id
    optional    string    body    Server certificate ID. This field is mandatory if the protocol is HTTPS.
  --type
    optional    string    body    Type: searchTool indicates the configuration of a listener for Elasticsearch/Opensearch, while viewTool indicates the configuration of a listener for Kibana/Opensearch Dashboard. The default is searchTool.
```

## Examples

1. Run `hcloud CSS CreateElbListener/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateElbListener/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ca_cert_id": "value",
    "protocol": "value",
    "protocol_port": 1,
    "server_cert_id": "value",
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateElbListener/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  elb_id
    string    Load balancer ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "elb_id": "56a83547-a55a-407a-8245-7f9b3a0606c0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
