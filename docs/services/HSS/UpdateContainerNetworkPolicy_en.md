# UpdateContainerNetworkPolicy

This API is used to configure the container cluster network update policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/container-network/{{cluster_id}}/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --policy_content
    required    object    body    Network policy content
  --policy_id
    required    string    body    Policy ID.
  --name
    optional    string    body    Policy Name
  --namespace
    optional    string    body    Namespaces
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UpdateContainerNetworkPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateContainerNetworkPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "allow pass",
    "namespace": "default",
    "policy_content": {
      "apiVersion": "networking.k8s.io/v1",
      "kind": "NetworkPolicy",
      "metadata": {
        "name": "test-network-policy",
        "namespace": "default"
      },
      "spec": {
        "egress": [
          {
            "ports": [
              {
                "endPort": 32768,
                "port": 32000,
                "protocol": "TCP"
              }
            ],
            "to": [
              {
                "ipBlock": {
                  "cidr": "172.17.0.0/16",
                  "except": [
                    "172.17.1.0/24"
                  ]
                },
                "namespaceSelector": {
                  "matchExpressions": [
                    {
                      "key": "namespace",
                      "operator": "In",
                      "values": [
                        "frontend"
                      ]
                    }
                  ],
                  "matchLabels": {
                    "role": "db"
                  }
                },
                "podSelector": {
                  "matchExpressions": [
                    {
                      "key": "namespace",
                      "operator": "In",
                      "values": [
                        "frontend"
                      ]
                    }
                  ],
                  "matchLabels": {
                    "role": "db"
                  }
                }
              }
            ]
          }
        ],
        "ingress": [
          {
            "from": [
              {
                "ipBlock": {
                  "cidr": "172.17.0.0/16",
                  "except": [
                    "172.17.1.0/24"
                  ]
                },
                "namespaceSelector": {
                  "matchExpressions": [
                    {
                      "key": "namespace",
                      "operator": "In",
                      "values": [
                        "frontend"
                      ]
                    }
                  ],
                  "matchLabels": {
                    "role": "db"
                  }
                },
                "podSelector": {
                  "matchExpressions": [
                    {
                      "key": "namespace",
                      "operator": "In",
                      "values": [
                        "frontend"
                      ]
                    }
                  ],
                  "matchLabels": {
                    "role": "db"
                  }
                }
              }
            ],
            "ports": [
              {
                "endPort": 32768,
                "port": 32000,
                "protocol": "TCP"
              }
            ]
          }
        ],
        "podSelector": {
          "matchExpressions": [
            {
              "key": "namespace",
              "operator": "In",
              "values": [
                "frontend"
              ]
            }
          ],
          "matchLabels": {
            "role": "db"
          }
        },
        "policyTypes": [
          "Egress"
        ]
      }
    },
    "policy_id": "asdasdqwecgfhxghsdlh"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UpdateContainerNetworkPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
