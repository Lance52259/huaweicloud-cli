# DeleteMember

This API is used to remove a backend server.

- Service: ELB (ELB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/elb/pools/{{pool_id}}/members/{{member_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --member_id
    required    string    path    **Definition**: Specifies the backend server ID. The member ID can be obtained by [querying the backend server list](ListMembers.xml).
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    > The value of this parameter is not the ID of the server but an ID automatically generated for the backend server that has already been associated with the load balancer.
  --pool_id
    required    string    path    **Definition**: Specifies the backend server group ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB DeleteMember/v3 --cli-profile=profileName --project_id=value --member_id=value --pool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
