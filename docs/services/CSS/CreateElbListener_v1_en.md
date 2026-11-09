# CreateElbListener

This interface is used for configuring the ES listener.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateElbListener/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateElbListener/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ca_cert_id": "string",
    "protocol": "string",
    "protocol_port": 0,
    "server_cert_id": "string",
    "type": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS CreateElbListener/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
