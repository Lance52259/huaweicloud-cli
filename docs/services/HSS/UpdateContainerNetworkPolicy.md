# UpdateContainerNetworkPolicy

容器集群网络更新配置策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/container-network/{{cluster_id}}/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --policy_content
    required    object    body    网络策略内容
  --policy_id
    required    string    body    策略Id
  --name
    optional    string    body    策略名称
  --namespace
    optional    string    body    命名空间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS UpdateContainerNetworkPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateContainerNetworkPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS UpdateContainerNetworkPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
