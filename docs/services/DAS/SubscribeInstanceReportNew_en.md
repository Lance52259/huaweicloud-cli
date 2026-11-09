# SubscribeInstanceReportNew

Subscribe instance report

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/health-report/{{instance_id}}/subscribe-instance-report`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS SubscribeInstanceReportNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SubscribeInstanceReportNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "obs-xxx",
    "endpoint": "user@example.com",
    "level": "warning",
    "protocol": "email",
    "service_uri": "http://xxx.com/service",
    "topic": "topic-xxx",
    "topic_urn": "urn:smn:cn-north-1:xxx:topic-xxx"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS SubscribeInstanceReportNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
