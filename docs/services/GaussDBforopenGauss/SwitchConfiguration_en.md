# SwitchConfiguration

This API is used to apply a parameter template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{config_id}}/apply`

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
  --config_id
    required    string    path    **Definition**:
    Parameter template ID.  Obtain the parameter template ID by referring to [Obtaining Parameter Templates](#EN-US_TOPIC_0000001977546618).
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
  --instance_ids.[N]
    required    array<string>    body    **Definition**:
    Instance IDs. Obtain the IDs of the instances that the parameter template can be applied to by referring to [Querying Instances That a Parameter Template Can Be Applied To](#EN-US_TOPIC_0000002014026293).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss SwitchConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SwitchConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss SwitchConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    ID of the job for creating an instance.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "bf26cf3c-d046-4080-bb45-f114be7afa5f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
