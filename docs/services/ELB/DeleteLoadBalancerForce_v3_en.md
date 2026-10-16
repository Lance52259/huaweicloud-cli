# DeleteLoadBalancerForce

This API is used to delete a load balancer and its associated resources, including the listeners, backend server groups, and backend servers.
Note:
+ If a load balancer has EIPs bound to it, the EIPs will be unbound from the load balancer.
+ If deletion protection is enabled for the load balancer, the load balancer and its associated resources cannot be deleted.
+ If deletion protection is enabled for any backend server group of the load balancer, the load balancer and its associated resources cannot be deleted.
+ If modification protection is enabled for the load balancer, the load balancer and its associated resources can be deleted.
[+ Backend server groups are either disassociated from the load balancer if they are associated with other load balancers or deleted if they are not associated with other load balancers.
+ When shared load balancers are deleted, their backend server groups will only be deleted.](tag:hc,hws_hk)

- Service: ELB (ELB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/force-elb`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB DeleteLoadBalancerForce/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
