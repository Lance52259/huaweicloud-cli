# BatchDeleteInstances

This API is used to delete instances in batches. **Data in the instances will be deleted without any backup. Exercise caution when performing this operation.**

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    **Definition**
    Operation to be performed on instances. Value: **delete**.
    **Constraints**
    N/A
    **Range**
     - **delete**
    **Default Value**
    N/A
  --all_failure
    optional    string    body    **Definition**
    When set to **reliability**, this parameter indicates that all RocketMQ instances that fail to be created will be deleted.
    **Constraints**
    N/A
    **Range**
    - **reliability**
    **Default Value**
    N/A
  --force_delete
    optional    boolean    body    **Definition**
    Whether to forcibly delete.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes, forcibly deleted instances are not moved to the recycle bin.
    - **false**: No, instances will be moved to the recycle bin after the recycle bin function is enabled.
    **Default Value**
    N/A
  --instances.[N]
    optional    array<string>    body    **Definition**
    List of instance IDs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ BatchDeleteInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ BatchDeleteInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "delete",
    "all_failure": "reliability",
    "force_delete": true,
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ BatchDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].result
    string    **Definition**
    Operation result.
    **Constraints**
    N/A
    **Range**
    - **success**
    - **failed**
    **Default Value**
    N/A
  results.[N].instance
    string    Instance ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "instance": "019cacb7-4ff0-4d3c-9f33-f5f7b7fdc0e6",
      "result": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
