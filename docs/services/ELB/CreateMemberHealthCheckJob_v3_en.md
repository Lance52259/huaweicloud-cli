# CreateMemberHealthCheckJob

This API is used to create a task for checking the configurations, network ACL rules, and security group rules of a backend server.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/members/{{member_id}}/health-check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --member_id
    required    string    path    **Definition**: Specifies the backend server ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_check.listener_id
    optional    string    body    **Definition**: Specifies the ID of a listener to query the status of the backend servers that are associated with this listener.
    
    **Range**: N/A
  --member_check.subject
    optional    string    body    **Definition**: Specifies the check items.
    
    **Range**:
    - **securityGroup**: security group checks
    - **networkAcl**: network ACL checks 
    - **config**: health check port checks
    - **all**: all check items
```

## Examples

```bash
hcloud ELB CreateMemberHealthCheckJob/v3 --cli-profile=profileName --project_id=value --member_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  member_check.job_id
    string    **Definition**: Specifies the task ID that is used to query the task execution result.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "member_check": {
    "job_id": "919221ce-0011-4558-81ca-2866e6e68a27"
  },
  "request_id": "9869f52f-b740-4075-bb29-6dd0008a1f1d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
