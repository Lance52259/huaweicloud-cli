# ShowLoadbalancersStatus

This API is used to query the status tree of a load balancer. You can use this API to query details about the associated listeners, backend server groups, backend servers, health checks, forwarding policies, and forwarding rules, helping you understand the topology of resources associated with the load balancer.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/statuses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    Specifies the load balancer ID.
```

## Examples

```bash
hcloud ELB ShowLoadbalancersStatus/v2 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statuses.loadbalancer.name
    string    Specifies the load balancer name.
  statuses.loadbalancer.id
    string    Specifies the load balancer ID.
  statuses.loadbalancer.listeners.[N].id
    string    Specifies the listener ID.
  statuses.loadbalancer.listeners.[N].name
    string    Specifies the name of the listener.
  statuses.loadbalancer.listeners.[N].pools.[N].id
    string    Specifies the ID of the backend server group.
  statuses.loadbalancer.listeners.[N].pools.[N].name
    string    Specifies the backend server group name.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].id
    string    Specifies the backend server ID.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].address
    string    Specifies the private IP address bound to the backend server.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].protocol_port
    integer    Specifies the port used by the backend server.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].operating_status
    string    Specifies the health of the backend server. The value can be one of the following: + **ONLINE**: The health check is successfully conducted and the backend server is running properly. + **OFFLINE**: The health check is abnormal. + **DISABLED**: The backend server does not exist. + **NO_MONITOR**: No health checks are configured.
  statuses.loadbalancer.listeners.[N].pools.[N].members.[N].provisioning_status
    string    Specifies the provisioning status of the listener. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.listeners.[N].pools.[N].operating_status
    string    Specifies the operating status of the backend server group. This parameter is reserved. The default value is **ONLINE**.
  statuses.loadbalancer.listeners.[N].pools.[N].provisioning_status
    string    Specifies the provisioning status of the backend server group. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.id
    string    Specifies the health check ID.
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.name
    string    Specifies the health check name.
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.type
    string    Specifies the health check protocol.
  statuses.loadbalancer.listeners.[N].pools.[N].healthmonitor.provisioning_status
    string    Specifies the provisioning status of the health check. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.listeners.[N].l7policies.[N].id
    string    Specifies the forwarding policy ID.
  statuses.loadbalancer.listeners.[N].l7policies.[N].name
    string    Specifies the forwarding policy name.
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].type
    string    Specifies the match content of a forwarding rule. **PATH**: matches the path in the request. **HOST_NAME**: matches the domain name in the request.
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].id
    string    Specifies the forwarding rule ID.
  statuses.loadbalancer.listeners.[N].l7policies.[N].rules.[N].provisioning_status
    string    Specifies the provisioning status of the forwarding rule. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.listeners.[N].l7policies.[N].action
    string    Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener. The value can be **REDIRECT_TO_POOL** or **REDIRECT_TO_LISTENER**.
  statuses.loadbalancer.listeners.[N].l7policies.[N].provisioning_status
    string    Specifies the provisioning status of the health check. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.listeners.[N].operating_status
    string    Specifies the operating status of the listener. This parameter is reserved. The default value is **ONLINE**.
  statuses.loadbalancer.listeners.[N].provisioning_status
    string    Specifies the provisioning status of the listener. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.pools.[N].id
    string    Specifies the ID of the backend server group.
  statuses.loadbalancer.pools.[N].name
    string    Specifies the backend server group name.
  statuses.loadbalancer.pools.[N].members.[N].id
    string    Specifies the backend server ID.
  statuses.loadbalancer.pools.[N].members.[N].address
    string    Specifies the private IP address bound to the backend server.
  statuses.loadbalancer.pools.[N].members.[N].protocol_port
    integer    Specifies the port used by the backend server.
  statuses.loadbalancer.pools.[N].members.[N].operating_status
    string    Specifies the health of the backend server. The value can be one of the following: + **ONLINE**: The health check is successfully conducted and the backend server is running properly. + **OFFLINE**: The health check is abnormal. + **DISABLED**: The backend server does not exist. + **NO_MONITOR**: No health checks are configured.
  statuses.loadbalancer.pools.[N].members.[N].provisioning_status
    string    Specifies the provisioning status of the listener. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.pools.[N].operating_status
    string    Specifies the operating status of the backend server group. This parameter is reserved. The default value is **ONLINE**.
  statuses.loadbalancer.pools.[N].provisioning_status
    string    Specifies the provisioning status of the backend server group. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.pools.[N].healthmonitor.id
    string    Specifies the health check ID.
  statuses.loadbalancer.pools.[N].healthmonitor.name
    string    Specifies the health check name.
  statuses.loadbalancer.pools.[N].healthmonitor.type
    string    Specifies the health check protocol.
  statuses.loadbalancer.pools.[N].healthmonitor.provisioning_status
    string    Specifies the provisioning status of the health check. This parameter is reserved. The default value is **ACTIVE**.
  statuses.loadbalancer.operating_status
    string    Specifies the operating status of the load balancer. This parameter is reserved. The default value is **ONLINE**.
  statuses.loadbalancer.provisioning_status
    string    Specifies the provisioning status of the load balancer. This parameter is reserved. The default value is **ACTIVE**.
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
