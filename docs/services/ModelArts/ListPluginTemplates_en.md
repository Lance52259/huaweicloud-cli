# ListPluginTemplates

This API is used to obtain plugin templates.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/plugintemplates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --poolName
    optional    string    query    **Definition**: Resource pool name. If this parameter is set, the list of plug-ins that meet the resource pool's installation requirements is queried.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --templateName
    optional    string    query    **Definition**: Plug-in name. If this parameter is set, the plug-in with the specified name is queried.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListPluginTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v1**
  kind
    string    API type. Options:
    - **PluginTemplateList**: plugin template list
  items.[N].apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v2**
  items.[N].kind
    string    Resource type. Options:
    - **PluginTemplate**: plugin template
  items.[N].metadata.name
    string    **Definition**: Name of the plugin template.
    **Range**: N/A
  items.[N].metadata.annotations.{*}
    string    Plugin template annotations in the format of key-value pairs.
  items.[N].spec.optional
    boolean    Controls whether the plugin is mandatory.
  items.[N].spec.type
    string    Plugin template type. Options:
    - **helm**: Helm type
    - **ccePlugin**: CCE type
  items.[N].spec.logoURL
    string    **Definition**: URL of the logo image.
    **Range**: N/A
  items.[N].spec.description
    string    Plugin template description.
  items.[N].spec.versions.[N].version
    string    Version number of the plugin template.
  items.[N].spec.versions.[N].creationTimestamp
    string    Creation time.
  items.[N].spec.versions.[N].inputs
    object    Plugin installation parameters.
  items.[N].spec.versions.[N].translate
    object    Translation information used by the GUI.
  items.[N].spec.versions.[N].description
    string    Version description.
  items.[N].spec.versions.[N].detail
    string    Version description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "apiVersion": "v2",
      "kind": "PluginTemplate",
      "metadata": {
        "annotations": {
          "os.modelarts.plugin/release.name": "NodeLocal DNSCache"
        },
        "name": "node-local-dns"
      },
      "spec": {
        "logoURL": "https://obs.com/plugintemplates/node-local-dnslogo.svg",
        "optional": true,
        "versions": [
          {
            "creationtimestamp": "2023-05-20T08:50:31Z",
            "description": "NodeLocal DNSCache improves Cluster DNS performance by running a dns caching agent on cluster nodes as a DaemonSet.",
            "inputs": {
              "parameters": {
                "custom": {
                  "annotations": {},
                  "enable_dnsconfig_admission": true,
                  "enable_namespace_admission": true,
                  "image": {
                    "args": {
                      "healthPort": 8080,
                      "interfaceName": "nodelocaldns",
                      "setupIptables": false,
                      "skipTeardown": true,
                      "syncInterval": "1ms",
                      "upstreamSvc": "coredns"
                    },
                    "name": "node-cache",
                    "pullPolicy": "Always"
                  },
                  "multiAZBalance": false,
                  "multiAZEnabled": false,
                  "nameserver": "",
                  "ndots": "5",
                  "node_match_expressions": [],
                  "search": "",
                  "tolerations": [
                    {
                      "effect": "NoExecute",
                      "key": "node.kubernetes.io/not-ready",
                      "operator": "Exists",
                      "tolerationSeconds": 60
                    },
                    {
                      "effect": "NoExecute",
                      "key": "node.kubernetes.io/unreachable",
                      "operator": "Exists",
                      "tolerationSeconds": 60
                    }
                  ],
                  "zones": [
                    {
                      "plugins": {
                        "cache": {
                          "denial": {},
                          "parameters": 30,
                          "prefetch": {},
                          "server_stale": false,
                          "success": {}
                        },
                        "debug": false,
                        "errors": true,
                        "forward": {
                          "expire": "",
                          "force_tcp": false,
                          "health_check": "",
                          "max_fails": "",
                          "parameters": "__PILLAR__UPSTREAM__SERVERS__",
                          "policy": "",
                          "prefer_udp": false
                        },
                        "log": {
                          "classes": "all",
                          "format": "combined"
                        },
                        "prometheus": true,
                        "reload": true
                      },
                      "zone": ".:53"
                    },
                    {
                      "plugins": {
                        "cache": {
                          "parameters": 30
                        },
                        "debug": false,
                        "errors": true,
                        "forward": {
                          "force_tcp": true,
                          "parameters": "__PILLAR__CLUSTER__DNS__"
                        },
                        "log": {
                          "classes": "all",
                          "format": "combined"
                        },
                        "prometheus": true,
                        "reload": true
                      },
                      "zone": "ip6.arpa:53"
                    },
                    {
                      "plugins": {
                        "cache": {
                          "parameters": 30
                        },
                        "debug": false,
                        "errors": true,
                        "forward": {
                          "force_tcp": true,
                          "parameters": "__PILLAR__CLUSTER__DNS__"
                        },
                        "log": {
                          "classes": "all",
                          "format": "combined"
                        },
                        "prometheus": true,
                        "reload": true
                      },
                      "zone": "in-addr.arpa:53"
                    },
                    {
                      "plugins": {
                        "cache": {
                          "denial": {
                            "size": 9984,
                            "ttl": 5
                          },
                          "parameters": 30,
                          "prefetch": {},
                          "success": {
                            "size": 9984,
                            "ttl": 30
                          }
                        },
                        "debug": false,
                        "errors": true,
                        "forward": {
                          "force_tcp": true,
                          "parameters": "__PILLAR__CLUSTER__DNS__"
                        },
                        "health": {
                          "port": 8080
                        },
                        "log": {
                          "classes": "all",
                          "format": "combined"
                        },
                        "prometheus": true,
                        "reload": true
                      },
                      "zone": "cluster.local:53"
                    }
                  ]
                },
                "flavor1": {
                  "description": "High available",
                  "is_default": true,
                  "name": "HA",
                  "replicas": 2,
                  "resources": [
                    {
                      "limitsCpu": "250m",
                      "limitsMem": "512Mi",
                      "name": "node-local-dns-admission-controller",
                      "replicas": 2,
                      "requestsCpu": "250m",
                      "requestsMem": "512Mi"
                    },
                    {
                      "limitsCpu": "500m",
                      "limitsMem": "512Mi",
                      "name": "node-local-dns-cache",
                      "requestsCpu": "25m",
                      "requestsMem": "5Mi"
                    }
                  ],
                  "size": "large"
                },
                "flavor2": {
                  "description": "Has only one instance",
                  "name": "Single",
                  "replicas": 1,
                  "resources": [
                    {
                      "limitsCpu": "250m",
                      "limitsMem": "512Mi",
                      "name": "node-local-dns-admission-controller",
                      "replicas": 1,
                      "requestsCpu": "250m",
                      "requestsMem": "512Mi"
                    },
                    {
                      "limitsCpu": "500m",
                      "limitsMem": "512Mi",
                      "name": "node-local-dns-cache",
                      "requestsCpu": "25m",
                      "requestsMem": "5Mi"
                    }
                  ],
                  "size": "small"
                },
                "flavor3": {
                  "description": "custom resources",
                  "name": "custom-resources",
                  "replicas": 2,
                  "resources": [
                    {
                      "limitsCpu": "250m",
                      "limitsMem": "512Mi",
                      "name": "node-local-dns-admission-controller",
                      "replicas": 2,
                      "requestsCpu": "250m",
                      "requestsMem": "512Mi"
                    },
                    {
                      "limitsCpu": "500m",
                      "limitsMem": "512Mi",
                      "name": "node-local-dns-cache",
                      "requestsCpu": "25m",
                      "requestsMem": "5Mi"
                    }
                  ],
                  "size": "custom"
                }
              }
            },
            "translate": {
              "zh_CN": {
                "description": {
                  "Parameters": {
                    "flavor1": {
                      "description": "Dual pods for the automatic DNSConfig injection controller increase the plug-in reliability.",
                      "name": "High availability"
                    },
                    "flavor2": {
                      "description": "A single pod for the automatic DNSConfig injection controller consumes fewer resources.",
                      "name": "Single instance"
                    },
                    "flavor3": {
                      "description": "Custom flavor",
                      "name": "Custom flavor"
                    }
                  },
                  "Parameters.flavor1.description": "Dual pods for the automatic DNSConfig injection controller increase the plug-in reliability.",
                  "Parameters.flavor1.name": "High availability",
                  "Parameters.flavor2.description": "A single pod for the automatic DNSConfig injection controller consumes fewer resources.",
                  "Parameters.flavor2.name": "Single instance",
                  "Parameters.flavor3.description": "Custom flavor",
                  "Parameters.flavor3.name": "Custom flavor"
                },
                "key": null,
                "plugintemplate": {
                  "changeLog": "Kubernetes v1.31 is supported. The admission-controller logs have been updated to stdout logs. node-local-dns supports custom health check ports.",
                  "components": {
                    "node-local-dns-admission-controller": {
                      "description": "Automatically adds DNSConfig to pods. The node-local-dNS-cache address is injected into the container's **/etc/resolv.conf** file. The container service then uses the local cache for DNS domain name resolution.",
                      "kind": "Deployment"
                    },
                    "node-local-dns-cache": {
                      "description": "Deploys a DNS cache proxy on each cluster node to boost DNS performance.",
                      "kind": "DaemonSet"
                    }
                  },
                  "description": "A DaemonSet that runs on cluster nodes and improves cluster DNS performance using DNS cache proxies"
                }
              }
            },
            "version": "1.6.63"
          }
        ]
      }
    }
  ],
  "kind": "PluginTemplateList"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Plugintemplate {name} not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
