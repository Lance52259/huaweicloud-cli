# SubscribeInstanceReportNew

Subscribe instance report

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/health-report/{{instance_id}}/subscribe-instance-report`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --endpoint
    required    string    body    Endpoint
  --level
    required    string    body    Level
  --protocol
    required    string    body    Protocol
  --service_uri
    required    string    body    Service uri
  --topic
    required    string    body    topic
  --topic_urn
    required    string    body    Topic urn
  --bucket_name
    optional    string    body    Bucket name
```

## Examples

1. Run `hcloud DAS SubscribeInstanceReportNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SubscribeInstanceReportNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_name": "value",
    "endpoint": "value",
    "level": "value",
    "protocol": "value",
    "service_uri": "value",
    "topic": "value",
    "topic_urn": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SubscribeInstanceReportNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
