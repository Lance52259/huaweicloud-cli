# ShowLoadBalancerStatus

This API is used to query the status tree of a load balancer and to show information about all resources associated with the load balancer.

When **admin_state_up** is set to **false** and **operating_status** to **OFFLINE** for a backend server, **DISABLE** is returned for **operating_status** of the backend server in the response of this API.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/statuses`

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
hcloud ELB ShowLoadBalancerStatus/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statuses.loadbalancer.name
    string    **Definition**: Specifies the load balancer name.
    
    **Range**: N/A
  statuses.loadbalancer.provisioning_status
    string    **Definition**: Specifies the provisioning status of the load balancer.
    
    **Range**:
    - **ACTIVE**: in use
    - **PENDING_DELETE**: deleting
  statuses.loadbalancer.listeners.[N].name
    string    **Definition**: Specifies the name of the listener.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the listener.
    
    **Range**:
    - **ACTIVE**: in use
  statuses.loadbalancer.listeners.[N].pools.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the backend server group.
    
    **Range**:
    - **ACTIVE**: in use
  statuses.loadbalancer.listeners.[N].pools.[N].name
    string    **Definition**: Specifies the backend server group name.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.type
    string    **Definition**: Specifies the health check protocol.
    
    **Range**: **TCP**, **UDP_CONNECT**, or **HTTP**. **UDP_CONNECT** indicates the UDP protocol.
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.id
    string    **Definition**: Specifies the health check ID.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.name
    string    **Definition**: Specifies the health check name.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.provisioning_status
    string    **Definition**: Specifies the provisioning status of the health check.
    
    **Range**: The value can only be **ACTIVE**, indicating that the health check is in use.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the backend server.
    
    **Range**: The value can only be **ACTIVE**, indicating that the backend server is in use.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].address
    string    **Definition**: Specifies the IP address of the backend server.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].protocol_port
    integer    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Range**: 1 to 65535
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server.
    
    **Range**:
    + **ONLINE**: The backend server is running normally.
    + **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    + **DISABLED**: The backend server is not available. This status is displayed only when **admin_state_up** of the backend server, or the backend server group to which it belongs, or the associated load balancer is set to **false** and the API for querying the load balancer status tree is called.
    + **OFFLINE**: The cloud server used as the backend server is stopped or does not exist.
    + **INITIAL**: Initial status of the backend server when health check is enabled.
    + **UNKNOWN**: The backend server group is not associated with a listener or the backend server is not associated with an ECS.
  statuses.loadbalancer.listeners.[N].pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].pools.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server group.
    
    **Range**:
    + **ONLINE**: The backend server group is running normally.
    + **DEGRADED**: This status is displayed only when **operating_status** of a backend server in the backend server group is set to **OFFLINE**.
    + **DISABLED**: This status is displayed only when **admin_state_up** of the backend server group or of the associated load balancer is set to **false**. 
    
    > **DEGRADED** and **DISABLED** are returned only when the API for querying the load balancer status tree is called.
  statuses.loadbalancer.listeners.[N].l7policies.[N].action
    string    **Definition**: Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener.
    
    **Range**:
    + **REDIRECT_TO_POOL**: Requests are forwarded to another backend server group.
    + **REDIRECT_TO_LISTENER**: Requests are redirected to an HTTPS listener.
  statuses.loadbalancer.listeners.[N].l7policies.[N].id
    string    **Definition**: Specifies the forwarding policy ID.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].l7policies.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding policy.
    
    **Range**:
    - **ACTIVE** (default): The forwarding policy is provisioned successfully.
    [- **ERROR**: The forwarding policy has the same rule as another forwarding policy added to the same listener.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
  statuses.loadbalancer.listeners.[N].l7policies.[N].name
    string    **Definition**: Specifies the forwarding policy name.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].id
    string    **Definition**: Specifies the ID of the forwarding rule.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].type
    string    **Definition**: Specifies the type of the match content.
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding rule.
    
    **Range**:
    - **ACTIVE** (default): The forwarding rule is in use.
    - **ERROR**: The forwarding policy has the same rule as another forwarding policy added to the same listener.
  statuses.loadbalancer.listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  statuses.loadbalancer.listeners.[N].operating_status
    string    **Definition**: Specifies the operating status of the listener.
    
    **Range**:
    - **ONLINE** (default): The listener is running normally.
    - **DEGRADED**: This status is displayed only when **provisioning_status** of a forwarding policy or a forwarding rule added to the listener is set to **ERROR** or **operating_status** is set to **OFFLINE** for a backend server associated with the listener.  
    - **DISABLED**: This status is displayed only when **admin_state_up** of the load balancer or of the listener is set to **false**. 
    
    > **DEGRADED** and **DISABLED** are returned only when the API for querying the load balancer status tree is called.
  statuses.loadbalancer.pools.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the backend server group.
    
    **Range**:
    - **ACTIVE**: in use
  statuses.loadbalancer.pools.[N].name
    string    **Definition**: Specifies the backend server group name.
    
    **Range**: N/A
  statuses.loadbalancer.pools.[N].healthmonitor.type
    string    **Definition**: Specifies the health check protocol.
    
    **Range**: **TCP**, **UDP_CONNECT**, or **HTTP**. **UDP_CONNECT** indicates the UDP protocol.
  statuses.loadbalancer.pools.[N].healthmonitor.id
    string    **Definition**: Specifies the health check ID.
    
    **Range**: N/A
  statuses.loadbalancer.pools.[N].healthmonitor.name
    string    **Definition**: Specifies the health check name.
    
    **Range**: N/A
  statuses.loadbalancer.pools.[N].healthmonitor.provisioning_status
    string    **Definition**: Specifies the provisioning status of the health check.
    
    **Range**: The value can only be **ACTIVE**, indicating that the health check is in use.
  statuses.loadbalancer.pools.[N].members.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the backend server.
    
    **Range**: The value can only be **ACTIVE**, indicating that the backend server is in use.
  statuses.loadbalancer.pools.[N].members.[N].address
    string    **Definition**: Specifies the IP address of the backend server.
    
    **Range**: N/A
  statuses.loadbalancer.pools.[N].members.[N].protocol_port
    integer    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Range**: 1 to 65535
  statuses.loadbalancer.pools.[N].members.[N].id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
  statuses.loadbalancer.pools.[N].members.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server.
    
    **Range**:
    + **ONLINE**: The backend server is running normally.
    + **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    + **DISABLED**: The backend server is not available. This status is displayed only when **admin_state_up** of the backend server, or the backend server group to which it belongs, or the associated load balancer is set to **false** and the API for querying the load balancer status tree is called.
    + **OFFLINE**: The cloud server used as the backend server is stopped or does not exist.
    + **INITIAL**: Initial status of the backend server when health check is enabled.
    + **UNKNOWN**: The backend server group is not associated with a listener or the backend server is not associated with an ECS.
  statuses.loadbalancer.pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  statuses.loadbalancer.pools.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server group.
    
    **Range**:
    + **ONLINE**: The backend server group is running normally.
    + **DEGRADED**: This status is displayed only when **operating_status** of a backend server in the backend server group is set to **OFFLINE**.
    + **DISABLED**: This status is displayed only when **admin_state_up** of the backend server group or of the associated load balancer is set to **false**. 
    
    > **DEGRADED** and **DISABLED** are returned only when the API for querying the load balancer status tree is called.
  statuses.loadbalancer.id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  statuses.loadbalancer.operating_status
    string    **Definition**: Specifies the operating status of the load balancer.
    
    **Range**:
    - **ONLINE**: The load balancer is running normally.
    - **FROZEN**: The load balancer is frozen.
    - **DEGRADED**: This status is displayed only when **operating_status** is set to **OFFLINE** for a backend server associated with the load balancer.
    - **DISABLED**: This status is displayed only when **admin_state_up** of the load balancer is set to **false**.
    
    > **DEGRADED** and **DISABLED** are returned only when the API for querying the load balancer status tree is called.
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statuses": {
    "loadbalancer": {
      "id": "38278031-cfca-44be-81be-a412f618773b",
      "listeners": [
        {
          "id": "eb84c5b4-9bc5-4bee-939d-3900fb05dc7b",
          "l7policies": [],
          "name": "listener-jy-1",
          "operating_status": "ONLINE",
          "pools": [
            {
              "healthmonitor": {
                "id": "7422b51a-0ed2-4702-9429-4f88349276c6",
                "name": "",
                "provisioning_status": "ACTIVE",
                "type": "TCP"
              },
              "id": "c54b3286-2349-4c5c-ade1-e6bb0b26ad18",
              "members": [
                {
                  "address": "192.168.44.11",
                  "id": "7bbf7151-0dce-4087-b316-06c7fa17b894",
                  "operating_status": "ONLINE",
                  "protocol_port": 80,
                  "provisioning_status": "ACTIVE"
                }
              ],
              "name": "pool-jy-1",
              "operating_status": "ONLINE",
              "provisioning_status": "ACTIVE"
            }
          ],
          "provisioning_status": "ACTIVE"
        }
      ],
      "name": "lb-jy",
      "operating_status": "ONLINE",
      "pools": [
        {
          "healthmonitor": {
            "id": "7422b51a-0ed2-4702-9429-4f88349276c6",
            "name": "",
            "provisioning_status": "ACTIVE",
            "type": "TCP"
          },
          "id": "c54b3286-2349-4c5c-ade1-e6bb0b26ad18",
          "members": [
            {
              "address": "192.168.44.11",
              "id": "7bbf7151-0dce-4087-b316-06c7fa17b894",
              "operating_status": "ONLINE",
              "protocol_port": 80,
              "provisioning_status": "ACTIVE"
            }
          ],
          "name": "pool-jy-1",
          "operating_status": "ONLINE",
          "provisioning_status": "ACTIVE"
        }
      ],
      "provisioning_status": "ACTIVE"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
