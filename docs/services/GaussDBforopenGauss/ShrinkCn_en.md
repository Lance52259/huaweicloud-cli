# ShrinkCn

This API is used to delete coordinator nodes (CNs).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/coordinators`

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
  --node_id_list.[N]
    required    array<string>    body    **Definition**：
    IDs of nodes to be deleted.
    **Constraints**：
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShrinkCn --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShrinkCn --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_id_list": [
      {}
    ]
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
hcloud GaussDBforopenGauss ShrinkCn --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**：
    ID of the job for changing an instance name.
    **Range**：
    N/A
  order_id
    string    **Definition**：
    Order ID. This parameter is returned only when your instance is billed at a yearly/monthly basis. No information is returned when you unsubscribe from a yearly/monthly instance that has expired.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "e96bbb23-e053-4bd0-b0b7-16ad3f5d9b6d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
