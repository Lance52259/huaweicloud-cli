# UpdateTopicAccessPolicy

This API is used to grant user permissions.

User management is supported only when SASL is enabled for the Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v1/{{project_id}}/instances/{{instance_id}}/topics/accesspolicy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topics.[N].name
    required    string    body    Topic name.
  --topics.[N].policies.[N].access_policy
    optional    string    body    Permission type.
    - **all**: publish and subscribe permissions.
    - **pub**: publish permissions.
    - **sub**: subscribe permissions.
    
    This parameter is mandatory when you set user permissions.
  --topics.[N].policies.[N].user_name
    optional    string    body    Username.
    
    This parameter is mandatory when you set user permissions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka UpdateTopicAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateTopicAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "topics": [
      {
        "name": "string",
        "policies": [
          {
            "access_policy": "all",
            "user_name": "string"
          }
        ]
      }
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
hcloud Kafka UpdateTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    Background task ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8a2c259182ab0e9d0182ab1882560010"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
