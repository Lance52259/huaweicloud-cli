# UpdateRedistributionControl

This API is used to modify parameters for data redistribution.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/redistribution-parameters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --redis_join_tables.[N].[N]
    optional    array<string>    body    -
  --redis_parallel_jobs
    optional    integer    body    **Definition**:
    Redistribution concurrency.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --redis_resource_level
    optional    string    body    **Definition**:
    Resource control level during redistribution.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss UpdateRedistributionControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss UpdateRedistributionControl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "redis_join_tables": [
      {}
    ],
    "redis_parallel_jobs": 0,
    "redis_resource_level": "string"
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
hcloud GaussDBforopenGauss UpdateRedistributionControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  result
    string    **Definition**:
    ID of the task for modifying redistribution parameters.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "result": "a8dbfbe2-8209-4ab9-b29a-8ba8595f0c79"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
