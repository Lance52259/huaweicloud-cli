# CreateDiagnosisTask

This API is used to create an instance diagnosis task.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/diagnosis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --group_name
    required    string    body    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id_list.[N]
    optional    array<string>    body    **Definition**
    Node ID list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ CreateDiagnosisTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ CreateDiagnosisTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_name": "string",
    "node_id_list": [
      {}
    ]
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  report_id
    string    **Definition**
    Report ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "report_id": "b00a070e-75e0-4463-b53e-fbc29dcff951"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
