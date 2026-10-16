# CreateLogtank

This API is used to create a log.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/logtanks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --logtank.loadbalancer_id
    required    string    body    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --logtank.log_group_id
    required    string    body    **Definition**: Specifies the log group ID. This parameter is available for all services other than ELB.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --logtank.log_topic_id
    required    string    body    **Definition**: Specifies the ID of the log subscription topic. This parameter is available for all services other than ELB.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB CreateLogtank/v3 --cli-profile=profileName --project_id=value --logtank.loadbalancer_id=value --logtank.log_group_id=value --logtank.log_topic_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  logtank.id
    string    **Definition**: Specifies the log ID.
    
    **Range**: N/A
  logtank.project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  logtank.loadbalancer_id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  logtank.log_group_id
    string    **Definition**: Specifies the log group ID.
    
    **Range**: N/A
  logtank.log_topic_id
    string    **Definition**: Specifies the log topic ID.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "logtank": {
    "id": "603e507f-3e18-498b-9460-01a3b6c28fc5",
    "loadbalancer_id": "47ecc304-3f1a-4cc6-9c1c-72add483b9ce",
    "log_group_id": "7733882e-f7fa-4fb0-a460-0605c48a2280",
    "log_topic_id": "5b9b8370-a1fc-4c59-a509-483a673c8a94",
    "project_id": "060576798a80d5762fafc01a9b5eedc7"
  },
  "request_id": "c5aea69b657295bef71cd05da2959206"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
