# ShowElbDetail

This interface is used to retrieve the load balancer information of the cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be queried.
```

## Examples

```bash
hcloud CSS ShowElbDetail/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  serverCertName
    string    Server certificate name.
  serverCertId
    string    Server Certificate ID.
  cacertName
    string    CA certificate name.
  cacertId
    string    CA certificate ID.
  elb_enable
    boolean    Whether to enable ELB.
    - true: turn on elb
    - false： turn off elb
  authentication_type
    string    Authentication method.
  loadBalancer.id
    string    Specifies the ID of a load balancer.
  loadBalancer.name
    string    Specifies the name of a load balancer.
  loadBalancer.guaranteed
    string    Indicates whether the load balancer is an exclusive load balancer.
  loadBalancer.description
    string    Descriptive information.
  loadBalancer.vpc_id
    string    The VPC ID to which the load balancer belongs, i.e., the Virtual Private Cloud ID.
  loadBalancer.provisioning_status
    string    The configuration status of the load balancer.
  loadBalancer.listeners.[N].id
    string    Listener ID.
  loadBalancer.vip_address
    string    The IPv4 virtual IP address of the load balancer.
  loadBalancer.vip_port_id
    string    The port ID corresponding to the IPv4 address of the load balancer.
  loadBalancer.ipv6_vip_address
    string    The IPv6 address of the load balancer.
  loadBalancer.publicips.[N].publicip_id
    string    Elastic Public IP Configuration ID.
  loadBalancer.publicips.[N].publicip_address
    string    Elastic Public IP Address.
  loadBalancer.publicips.[N].ip_version
    integer    IP version information.
  listener.id
    string    Listener ID.
  listener.name
    string    The name of the listener.
  listener.protocol
    string    The listening protocol of the listener.
  listener.protocol_port
    integer    The front-end listening port of the listener.
  listener.default_tls_container_ref
    string    -
  listener.client_ca_tls_container_ref
    string    -
  listener.ipgroup.type
    string    **Parameter Explanation**：
    The type of access control group.
    **Range of values**：
    - white:Whitelist, Only allows access from specified IP addresses.
    - black:Blacklist, Access from specified IP addresses is not allowed.
  listener.ipgroup.ipgroup_id
    string    The ID of the access control group associated with the listener. It is mandatory during creation but optional during updates.
  listener.ipgroup.enable_ipgroup
    boolean    The status of the access control group.
  healthmonitors.[N].id
    string    **Parameter Explanation**：
    Health check ID.
    **Range of values**：
    Not involved
  healthmonitors.[N].name
    string    Backend server name.
  healthmonitors.[N].address
    string    The IP address corresponding to the backend server.
  healthmonitors.[N].protocol_port
    integer    Backend server service port number.
  healthmonitors.[N].operating_status
    string    The health status of the device-cloud server.
  healthmonitors.[N].instance_id
    string    The instance ID associated with the member.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authentication_type": "single",
  "cacertId": null,
  "cacertName": null,
  "elb_enable": true,
  "healthmonitors": [
    {
      "address": "10.0.0.87",
      "id": "bac86342-2222-43e6-817f-57f040a174a6",
      "name": "",
      "operating_status": "ONLINE",
      "protocol_port": 9200
    },
    {
      "address": "10.0.0.61",
      "id": "d935b82c-f94b-4ae0-9997-ddc90885d8c6",
      "name": "",
      "operating_status": "ONLINE",
      "protocol_port": 9200
    }
  ],
  "listener": {
    "id": "41ff041d-c7b9-4142-9167-fa93d54f97da",
    "ipgroup": null,
    "name": "css-searchServer",
    "protocol": "HTTPS",
    "protocol_port": 9265
  },
  "loadBalancer": {
    "billing_info": null,
    "description": "",
    "guaranteed": "true",
    "id": "5d45faad-6cb3-479b-96b8-3e2de0cc6268",
    "listeners": [
      {
        "id": "011d14fa-908b-4cd9-b0d6-0768ddc6cb71"
      },
      {
        "id": "04b86029-c281-4490-a3bd-5ea1266658ba"
      }
    ],
    "name": "elb-css",
    "provisioning_status": "ACTIVE",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "100.1.1.1",
        "publicip_id": "f678e23c-96a5-49e8-8ea2-bd8b47d41e78"
      }
    ],
    "vip_address": "10.0.0.1",
    "vpc_id": "4f3deec3-efa8-4598-bf91-560aad1377a3"
  },
  "serverCertId": "82375af01c0d40f6a44c15962c570625",
  "serverCertName": "server1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
