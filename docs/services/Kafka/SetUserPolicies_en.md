# SetUserPolicies

This API is used to create or delete a user policy.

Available only for Kafka instances with SASL enabled.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/users/{{user_name}}/access-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**:
    Message engine.
    **Constraints**:
    N/A
    **Range**:
    kafka
    **Default Value**:
    kafka
  --instance_id
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user_name
    required    string    path    **Definition**:
    Username.
    **Constraints**:
    N/A
    **Range**:
    Usernames that have been created.
    **Default Value**:
    N/A
  --action
    optional    string    body    **Definition**:
    Operation name.
    **Constraints**:
    N/A
    **Range**:
    - **create**: submits a user policy creation task.
    - **delete**: submits a user policy deletion task.
    **Default Value**:
    N/A
  --policies.[N].access_policy
    optional    string    body    **Definition**:
    Permission type.
    **Constraints**:
    N/A
    **Range**:
    - **all**: subscribe and publish permissions.
    - **pub**: publish permissions.
    - **sub**: subscribe permissions.
    **Default Value**:
    N/A
  --policies.[N].pattern_type
    optional    string    body    **Definition**:
    Matching mode.
    **Constraints**:
    N/A
    **Range**:
    - **LITERAL**: exact match.
    - **PREFIXED**: prefix match.
    **Default Value**:
    N/A
  --policies.[N].resource_name
    optional    string    body    **Definition**:
    Resource name.
    **Constraints**:
    N/A
    **Range**:
    - Existing topic name.
    - Prefix that complies with the topic name rule.
    - * indicates that all topics are matched.
    **Default Value**:
    N/A
  --policies.[N].resource_type
    optional    string    body    **Definition**:
    Resource type.
    **Constraints**:
    N/A
    **Range**:
    - **TOPIC**: The resource type is topic.
    **Default Value**:
    TOPIC
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka SetUserPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka SetUserPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "create",
    "policies": [
      {
        "access_policy": "all",
        "pattern_type": "LITERAL",
        "resource_name": "string",
        "resource_type": "string"
      }
    ]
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
hcloud Kafka SetUserPolicies --cli-profile=profileName --cli-jsonInput=request.json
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
