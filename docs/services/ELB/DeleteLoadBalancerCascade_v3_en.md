# DeleteLoadBalancerCascade

This API is used to delete a load balancer and its associated resources, including the listeners, backend server groups, backend servers, and EIPs. 
Note: Backend server groups are either disassociated from the load balancer if they are associated with other load balancers or deleted if they are not associated with other load balancers.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/delete-cascade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.public_ip
    optional    boolean    body    **Definition**: Specifies whether to release EIPs after the load balancer is deleted.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: The EIPs will be released.
    - **false**: The EIPs will be unbound from the load balancer but not released.
    
    **Default value**: **false**
  --loadbalancer.unbounded_pool
    optional    boolean    body    **Definition**: Specifies whether to delete the associated backend server group.
    
    **Constraints**:
    - For shared load balancers, the parameter can only be set to **true**.
    [- If this backend server group is associated with other load balancers, the backend server group will not be deleted even if this parameter is set to **true**.](tag: hws,hws_hk)
    
    **Range**:
    - **true**: The backend server group will be deleted.
    - **false**: The backend server group will be disassociated from the load balancer but not deleted.
    
    **Default value**: **true**
```

## Examples

```bash
hcloud ELB DeleteLoadBalancerCascade/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
