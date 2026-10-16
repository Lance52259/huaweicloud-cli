# UpdateTopicAccessPolicy

This API is used to grant user permissions.

User management is supported only when SASL is enabled for the Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v1/{{project_id}}/instances/{{instance_id}}/topics/accesspolicy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Kafka UpdateTopicAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateTopicAccessPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "topics": [
      {
        "name": "value",
        "policies": [
          {
            "access_policy": "value",
            "user_name": "value"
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

```bash
hcloud Kafka UpdateTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
