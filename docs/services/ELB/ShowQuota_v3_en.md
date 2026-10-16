# ShowQuota

This API is used to query the quotas of load balancers and related resources in a specific project. The API returns only the total quota, not the used quota. To query the used quota, you can call the API (GET /v3/{project_id}/elb/quotas/details) to query quota usage details.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ELB ShowQuota/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  quota.project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  quota.loadbalancer
    integer    **Definition**: Specifies the load balancer quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.certificate
    integer    **Definition**: Specifies the certificate quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.listener
    integer    **Definition**: Specifies the listener quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.l7policy
    integer    **Definition**: Specifies the forwarding policy quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.condition_per_policy
    integer    **Definition**: Specifies the maximum number of forwarding conditions per forwarding policy.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.pool
    integer    **Definition**: Specifies the backend server group quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.healthmonitor
    integer    **Definition**: Specifies the health check quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.member
    integer    **Definition**: Specifies the backend server quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.members_per_pool
    integer    **Definition**: Specifies the maximum number of backend servers in a backend server group.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.listeners_per_pool
    integer    **Definition**: Specifies the maximum number of listeners that can be associated with a backend server group.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.ipgroup
    integer    **Definition**: Specifies the IP address group quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  quota.ipgroup_bindings
    integer    **Definition**: Specifies the maximum number of listeners that can be associated with an IP address group.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  quota.ipgroup_max_length
    integer    **Definition**: Specifies the maximum number of IP entries that can be added to an IP address group.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  quota.ipgroups_per_listener
    integer    **Definition**: Specifies the maximum number of IP address groups that can be associated with a listener.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.security_policy
    integer    **Definition**: Specifies the custom security policy quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  quota.listeners_per_loadbalancer
    integer    **Definition**: Specifies the maximum number of listeners that can be associated with a load balancer.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
    
    > The maximum number of listeners that can be added to each load balancer is not limited, but it is recommended that the listeners not exceed the default quota.
  quota.pools_per_l7policy
    integer    **Definition**: Specifies the maximum number of backend server groups that can be associated with a forwarding policy.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.l7policies_per_listener
    integer    **Definition**: Specifies the maximum number of forwarding policies that can be associated with a listener.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.free_instance_members_per_pool
    integer    **Definition**: Specifies the maximum number of backend servers that can be added to a backend server group for free.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quota.free_instance_listeners_per_loadbalancer
    integer    **Definition**: Specifies the maximum number of listeners that can be associated with a load balancer for free.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota": {
    "certificate": -1,
    "condition_per_policy": 10,
    "free_instance_listeners_per_loadbalancer": 5,
    "free_instance_members_per_pool": 10,
    "healthmonitor": -1,
    "ipgroup": 1000,
    "ipgroup_bindings": 50,
    "ipgroup_max_length": 300,
    "ipgroups_per_listener": 2,
    "l7policies_per_listener": 100,
    "l7policy": 2000,
    "listener": 1500,
    "listeners_per_loadbalancer": 50,
    "listeners_per_pool": 50,
    "loadbalancer": 100000,
    "member": 10000,
    "members_per_pool": 1000,
    "pool": 5000,
    "pools_per_l7policy": 5,
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "security_policy": 50
  },
  "request_id": "c6f3d7fe99bb1d8aa29e148097dab0d0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
