# UpdateInstanceUser

This API is used to modify user parameters.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine.
  --instance_id
    required    string    path    Instance ID.
  --user_name
    required    string    path    Username.
  --new_password
    optional    string    body    New password.
    
    It cannot be the username or the username spelled backwards.
    The password must meet the following complexity requirements:
    - Can contain 8 to 32 characters.
    - Must contain at least three of the following character types:
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters include (`~!@#$ %^&*()-_=+\|[{}]:'",<.>/?) and spaces, and cannot start with a hyphen (-).
  --user_desc
    optional    string    body    User description.
  --user_name
    optional    string    body    Username.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka UpdateInstanceUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateInstanceUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "new_password": "string",
    "user_desc": "string",
    "user_name": "string"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka UpdateInstanceUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
