# RestoreRedisData

This API is used to import data to an existing instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/redis/instances/{{instance_id}}/recovery`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Explanation：**
    Instance ID. To obtain this value, see Obtaining a Project ID. If you have not applied for an instance, call the API for creating an instance.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  --recovery_info.bucket_name
    optional    string    body    **Explanation：**
    OBS bucket of the backup file.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  --recovery_info.files.[N]
    optional    array<string>    body    **Explanation：**
    Backup file name.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL RestoreRedisData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL RestoreRedisData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "recovery_info": {
      "bucket_name": "string",
      "files": [
        {}
      ]
    }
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
hcloud GaussDBforNoSQL RestoreRedisData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Explanation：**
    Task ID.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
