# ShowClusterAccessInfo

This API is used to query the cluster access information. The cluster ID must comply with the Kubernetes UUID format rules, and you must have the permission to query the corresponding cluster. Otherwise, the authentication fails. The agent certificate can be downloaded only once. This API is only used to query the access information of third-party clusters. If a CCE cluster ID is transferred, 400 will be returned.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clusters/{{clusterid}}/accessinfo`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --region
    optional    string    query    Access region. This parameter is mandatory for clusters accessed over a private network.
  --vpcendpoint
    optional    string    query    IP address of the VPC endpoint for accessing on-premises clusters. This parameter is mandatory for clusters on the private network.
    
    For details about how to create a VPC endpoint and query the IP address, see [Creating a VPC Endpoint](https://support.huaweicloud.com/intl/en-us/usermanual-ucs/ucs_01_0336.html#section2).
```

## Examples

```bash
hcloud UCS ShowClusterAccessInfo --cli-profile=profileName --clusterid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "apiVersion": "apps/v1",
    "kind": "Deployment",
    "metadata": {
      "labels": {
        "app": "proxy-agent"
      },
      "name": "proxy-agent",
      "namespace": "kube-system"
    },
    "spec": {
      "replicas": 2,
      "template": {
        "metadata": {
          "labels": {
            "app": "proxy-agent"
          }
        },
        "spec": {
          "containers": [
            {
              "args": [
                "--logtostderr=true",
                "--ca-cert=/var/certs/agent/ca.crt",
                "--agent-cert=/var/certs/agent/proxy-agent.crt",
                "--agent-key=/var/certs/agent/proxy-agent.key",
                "--proxy-server-host=proxyurl.ucs.myhuaweicloud.com",
                "--proxy-server-port=30123",
                "--agent-id={uuid}",
                "--agent-identifiers=host={ip_addr}"
              ],
              "command": [
                "/proxy-agent"
              ],
              "image": "{image_addr}",
              "imagePullPolicy": "IfNotPresent",
              "name": "proxy-agent"
            }
          ],
          "hostAliases": [
            {
              "hostnames": [
                "proxyurl.ucs.myhuaweicloud.com"
              ],
              "ip": "{ip_addr}"
            }
          ],
          "priorityClassName": "system-cluster-critical",
          "tolerations": [
            {
              "key": "role",
              "operator": "Equal",
              "value": "manage"
            }
          ]
        }
      }
    }
  },
  {
    "apiVersion": "v1",
    "data": {
      "ca.crt": "{ca crt}",
      "common_shared.key": "{common_shared key}",
      "proxy-agent.crt": "{proxy-agent crt}",
      "proxy-agent.key": "{proxy-agent key}",
      "root.key": "{root key}"
    },
    "kind": "Secret",
    "metadata": {
      "name": "proxy-agent-cert",
      "namespace": "kube-system"
    },
    "type": "Opaque"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
