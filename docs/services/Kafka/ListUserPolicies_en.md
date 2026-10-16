# ListUserPolicies

This API is used to query a user policy.

Available only for Kafka instances with SASL enabled.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/users/{{user_name}}/access-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud Kafka ListUserPolicies --cli-profile=profileName --project_id=value --engine=value --instance_id=value --user_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_name
    string    **Definition**
    Username.
    **Range**
    N/A
  total
    integer    **Definition**
    Total number of user permissions.
    **Range**
    N/A
  policies.[N].resource_type
    string    **Definition**:
    Resource type.
    **Range**:
    - **TOPIC**: The resource type is topic.
  policies.[N].resource_name
    string    **Definition**:
    Resource name.
    **Range**:
    - Existing topic names.
    - Prefix that complies with the topic name rule.
    - * indicates that all topics are matched.
  policies.[N].pattern_type
    string    **Definition**:
    Matching mode.
    **Range**:
    - **LITERAL**: exact match.
    - **PREFIXED**: prefix match.
  policies.[N].access_policy
    string    **Definition**:
    Permission type.
    **Range**:
    - **all**: subscribe and publish permissions.
    - **pub**: publish permissions.
    - **sub**: subscribe permissions.
  policies.[N].acl_permission_type
    string    **Definition**:
    ACL permission type.
    **Range**:
    - **ALLOW**: allows users to perform certain operations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "access_policy": "sub",
      "acl_permission_type": "ALLOW",
      "pattern_type": "LITERAL",
      "resource_name": "topic1",
      "resource_type": "TOPIC"
    },
    {
      "access_policy": "pub",
      "acl_permission_type": "ALLOW",
      "pattern_type": "PREFIXED",
      "resource_name": "prefix",
      "resource_type": "TOPIC"
    },
    {
      "access_policy": "all",
      "acl_permission_type": "ALLOW",
      "pattern_type": "LITERAL",
      "resource_name": "*",
      "resource_type": "TOPIC"
    }
  ],
  "total": 3,
  "user_name": "user_name_1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
