# UpdateTopicAccessPolicy

This API is used to update the permission of a topic.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics/accesspolicy`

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
    required    string    body    Permission type.
     - **all**: publish+subscribe
     - **pub**: publish
     - **sub**: subscribe
  --topics.[N].policies.[N].app_id
    required    string    body    Application ID.
  --topics.[N].policies.[N].app_name
    required    string    body    Application name.
  --topics.[N].description
    optional    string    body    Description.
  --topics.[N].policies.[N].owner
    optional    boolean    body    Whether the application is the one selected during topic creation.
    
     The default value is false.
  --topics.[N].policies.[N].tag
    optional    string    body    Tag corresponding to the permission type.
    
     When the permission type is **all**, publish and subscribe tags are separated by ampersands (&).
    
     Multiple tags are separated by double vertical bars (||).
  --topics.[N].sensitive_word
    optional    string    body    Sensitive field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateTopicAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateTopicAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "topics": [
      {
        "description": "string",
        "name": "string",
        "policies": [
          {
            "access_policy": "all",
            "app_id": "string",
            "app_name": "string",
            "owner": true,
            "tag": "string"
          }
        ],
        "sensitive_word": "string"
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
hcloud ROMA UpdateTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
