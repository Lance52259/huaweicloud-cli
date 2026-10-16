# CreateConnector

This API is used to enable Smart Connect so you can create a connector.

[**This API is only available for pay-per-use instances.**](tag:hws,hws_hk,g42,hk_g42,ctc,cmcc)

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/connector`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --node_cnt
    optional    integer    body    Number of connectors. Min.: 2.
    The default value is **2** if it is not specified.
  --spec_code
    optional    string    body    Specification code of the connector. This parameter is mandatory only for old instance flavors.
  --specification
    optional    string    body    Bandwidth for deploying Smart Connect, that is, the maximum amount of data transferred per unit time. Use the bandwidth of the current instance. [This parameter is mandatory only for earlier instance flavors.
    Range:
      - **100 MB**
      - **300 MB**
      - **600 MB**
      - **1200 MB**](tag:hws,hws_hk,g42,hk_g42,ctc)
```

## Examples

1. Run `hcloud Kafka CreateConnector --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateConnector --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_cnt": 1,
    "spec_code": "value",
    "specification": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateConnector --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
  connector_id
    string    Instance dump ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connector_id": "55b78880-9077-4c74-ad5a-6868555f76a4",
  "job_id": "7c3ec20c-11de-4df9-acc0-7ef1dea25dfe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
