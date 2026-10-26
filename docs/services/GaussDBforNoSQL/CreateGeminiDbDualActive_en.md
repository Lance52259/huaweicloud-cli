# CreateGeminiDbDualActive

This API allows you to create active-active instances in different regions, so that their data can be synchronized.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/dual-active-relationship`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Explanation:
    Instance ID
    Constraints:
    N/A
    Values:
    N/A
    Default value:
    N/A
  --destination_instance_id
    required    string    body    **Definition:**
    ID of the destination instance in the active-active pair.
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --destination_region
    required    string    body    **Definition:**
    Region where the destination instance of the active-active pair is located.
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --tables.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL CreateGeminiDbDualActive --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateGeminiDbDualActive --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "destination_instance_id": "value",
    "destination_region": "value",
    "tables": [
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
hcloud GaussDBforNoSQL CreateGeminiDbDualActive --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
