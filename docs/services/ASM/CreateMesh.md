# CreateMesh

该API用于创建一个网格。

- 云服务：ASM（ASM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/meshes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --apiVersion
    required    string    body    API版本，固定值“v1”，该值不可修改
  --kind
    required    string    body    API类型，固定值“Mesh”或“mesh”，该值不可修改
  --metadata.name
    required    string    body    网格名称。
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-64位，且不能以中划线(-)结尾
  --spec.extendParams.clusters.[N].clusterID
    required    string    body    集群ID，资源唯一标识，通过该ID查询需要添加的集群
  --spec.extendParams.clusters.[N].installation.nodes.fieldSelector.key
    required    string    body    Key值
  --spec.extendParams.clusters.[N].installation.nodes.fieldSelector.operator
    required    string    body    操作符，仅支持取值"In"
  --spec.extendParams.clusters.[N].installation.nodes.fieldSelector.values.[N]
    required    array<string>    body    Value值
  --spec.type
    required    string    body    网格类型。
    取值范围：
    - InCluster: 集群内控制平面形态，基础版网格取值为InCluster。目前仅支持该类型。
  --metadata.annotations.{*}
    optional    string    body    网格注解，由key/value组成：
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
  --metadata.creationTimestamp
    optional    string    body    网格创建时间
  --metadata.labels.{*}
    optional    string    body    网格标签，由key/value组成：
    
    
    ```
    
    "labels": {
       "key1" : "value1",
       "key2" : "value2"
    }
    
    ```
  --metadata.uid
    optional    string    body    网格ID，资源唯一标识，创建成功后自动生成，填写无效
  --spec.config.proxyConfig.excludeIPRanges
    optional    string    body    排除拦截对外访问的地址范围，以半角英文逗号（,）分隔的IP网段
  --spec.config.proxyConfig.excludeInboundPorts
    optional    string    body    排除拦截访问服务的端口，以半角英文逗号（,）分隔的入站端口列表
  --spec.config.proxyConfig.excludeOutboundPorts
    optional    string    body    排除拦截对外访问端口，以半角英文逗号（,）分隔的出站端口列表
  --spec.config.proxyConfig.includeIPRanges
    optional    string    body    拦截对外访问的地址范围，以半角英文逗号（,）分隔的IP网段
  --spec.config.proxyConfig.includeInboundPorts
    optional    string    body    拦截访问服务的端口，以半角英文逗号（,）分隔的入站端口列表
  --spec.config.proxyConfig.includeOutboundPorts
    optional    string    body    拦截对外访问端口，以半角英文逗号（,）分隔的出站端口列表
  --spec.config.telemetryConfig.accessLogging.lts.[N].logGroupID
    optional    string    body    AccessLog日志组ID
  --spec.config.telemetryConfig.accessLogging.lts.[N].logStreamID
    optional    string    body    AccessLog输出日志流ID
  --spec.config.telemetryConfig.metrics.aom.[N].instanceID
    optional    string    body    AOM实例ID。
  --spec.config.telemetryConfig.tracing.defaultProviders.[N]
    optional    array<string>    body    tracing默认上报的provider名称，必须与extensionProviders中的name字段匹配，或使用ASM预设的provider "apm-otel"。
    如果使用"apm-otel"，需确认当前region已支持APM2.0且网格版本大于1.18。
  --spec.config.telemetryConfig.tracing.extensionProviders.[N].name
    optional    string    body    provider实例name
  --spec.config.telemetryConfig.tracing.extensionProviders.[N].zipkin.port
    optional    integer    body    zipkin服务端口
  --spec.config.telemetryConfig.tracing.extensionProviders.[N].zipkin.service
    optional    string    body    zipkin服务地址
  --spec.config.telemetryConfig.tracing.randomSamplingPercentage
    optional    number    body    tracing采样率
  --spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.key
    optional    string    body    Key值
  --spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.operator
    optional    string    body    操作符，仅支持取值"In"
  --spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.values.[N]
    optional    array<string>    body    Value值
  --spec.ipv6Enable
    optional    boolean    body    网格是否支持IPV6
  --spec.tags.[N].key
    optional    string    body    Key值。
    
    不能为空，最多支持128个字符
    
    可用UTF-8格式表示的汉字、字母、数字和空格
    
    支持部分特殊字符：_.:/=+-@
    
    不能以"_sys_"开头
  --spec.tags.[N].value
    optional    string    body    Value值。
    
    可以为空但不能缺省，最多支持255个字符
    
    可用UTF-8格式表示的汉字、字母、数字和空格
    
    支持部分特殊字符：_.:/=+-@
  --spec.version
    optional    string    body    **参数解释：**
    网格版本，与Istio社区基线版本保持一致，建议选择最新商用版本。
    
    在ASM控制台支持创建多种版本的网格。可登录ASM控制台创建网格，在“版本”处获取到网格版本。
    **约束限制：**
    格式必须为：vX.Y[.Z[-rN]]，例如 v1.18，v1.18.7，v1.18.7-r1 都将创建1.18版本的网格
    - X: 对应社区Istio的主要版本
    - Y: 对应社区Istio的次要版本
    - Z: 对应社区Istio的补丁版本
    - N: 对应ASM补丁版本
    
    **取值范围：**
    不涉及
    **默认取值：**
    - 若不配置，默认创建最新版本的网格。
    - 若指定网格基线版本但是不指定具体r版本，则系统默认选择对应网格版本的最新r版本。建议不指定具体r版本由系统选择最新版本。
  --status.phase
    optional    string    body    网格状态，取值如下
    - Running：运行中，表示网格处于正常运行状态
    - Creating：创建中，表示网格正处于创建过程中
    - CreateFailed：创建失败
    - Deleting：删除中，表示网格正处于删除过程中
    - DeleteFailed：删除失败
    - Upgrading：升级中，表示网格正处于升级过程中
    - UpgradeFailed：升级失败
    - RollingBack：回滚中，表示网格正处于回滚过程中
    - RollbackFailed：回滚失败
  --status.updateTimestamp
    optional    string    body    网格更新时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ASM CreateMesh --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ASM CreateMesh --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "uid": "string"
    },
    "spec": {
      "config": {
        "proxyConfig": {
          "excludeIPRanges": "string",
          "excludeInboundPorts": "string",
          "excludeOutboundPorts": "string",
          "includeIPRanges": "string",
          "includeInboundPorts": "string",
          "includeOutboundPorts": "string"
        },
        "telemetryConfig": {
          "accessLogging": {
            "lts": [
              {
                "logGroupID": "string",
                "logStreamID": "string"
              }
            ]
          },
          "metrics": {
            "aom": [
              {
                "instanceID": "string"
              }
            ]
          },
          "tracing": {
            "defaultProviders": [
              {}
            ],
            "extensionProviders": [
              {
                "name": "string",
                "zipkin": {
                  "port": 0,
                  "service": "string"
                }
              }
            ],
            "randomSamplingPercentage": 0
          }
        }
      },
      "extendParams": {
        "clusters": [
          {
            "clusterID": "string",
            "injection": {
              "namespaces": {
                "fieldSelector": {
                  "key": "string",
                  "operator": "string",
                  "values": [
                    {}
                  ]
                }
              }
            },
            "installation": {
              "nodes": {
                "fieldSelector": {
                  "key": "string",
                  "operator": "string",
                  "values": [
                    {}
                  ]
                }
              }
            }
          }
        ]
      },
      "ipv6Enable": true,
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "type": "InCluster",
      "version": "string"
    },
    "status": {
      "phase": "string",
      "updateTimestamp": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ASM CreateMesh --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  apiVersion
    string    API版本，固定值“v1”，该值不可修改
  kind
    string    API类型，固定值“Mesh”或“mesh”，该值不可修改
  metadata.name
    string    网格名称。
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-64位，且不能以中划线(-)结尾
  metadata.uid
    string    网格ID，资源唯一标识，创建成功后自动生成，填写无效
  metadata.annotations.{*}
    string    网格注解，由key/value组成：
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
  metadata.labels.{*}
    string    网格标签，由key/value组成：
    
    
    ```
    
    "labels": {
       "key1" : "value1",
       "key2" : "value2"
    }
    
    ```
  metadata.creationTimestamp
    string    网格创建时间
  spec.type
    string    网格类型。
    取值范围：
    - InCluster: 集群内控制平面形态，基础版网格取值为InCluster。目前仅支持该类型。
  spec.version
    string    **参数解释：**
    网格版本，与Istio社区基线版本保持一致，建议选择最新商用版本。
    
    在ASM控制台支持创建多种版本的网格。可登录ASM控制台创建网格，在“版本”处获取到网格版本。
    **约束限制：**
    格式必须为：vX.Y[.Z[-rN]]，例如 v1.18，v1.18.7，v1.18.7-r1 都将创建1.18版本的网格
    - X: 对应社区Istio的主要版本
    - Y: 对应社区Istio的次要版本
    - Z: 对应社区Istio的补丁版本
    - N: 对应ASM补丁版本
    
    **取值范围：**
    不涉及
    **默认取值：**
    - 若不配置，默认创建最新版本的网格。
    - 若指定网格基线版本但是不指定具体r版本，则系统默认选择对应网格版本的最新r版本。建议不指定具体r版本由系统选择最新版本。
  spec.extendParams.clusters.[N].clusterID
    string    集群ID，资源唯一标识，通过该ID查询需要添加的集群
  spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.key
    string    Key值
  spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.operator
    string    操作符，仅支持取值"In"
  spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.values.[N]
    array<string>    Value值
  spec.extendParams.clusters.[N].installation.nodes.fieldSelector.key
    string    Key值
  spec.extendParams.clusters.[N].installation.nodes.fieldSelector.operator
    string    操作符，仅支持取值"In"
  spec.extendParams.clusters.[N].installation.nodes.fieldSelector.values.[N]
    array<string>    Value值
  spec.ipv6Enable
    boolean    网格是否支持IPV6
  spec.tags.[N].key
    string    Key值。
    
    不能为空，最多支持128个字符
    
    可用UTF-8格式表示的汉字、字母、数字和空格
    
    支持部分特殊字符：_.:/=+-@
    
    不能以"_sys_"开头
  spec.tags.[N].value
    string    Value值。
    
    可以为空但不能缺省，最多支持255个字符
    
    可用UTF-8格式表示的汉字、字母、数字和空格
    
    支持部分特殊字符：_.:/=+-@
  spec.config.proxyConfig.includeIPRanges
    string    拦截对外访问的地址范围，以半角英文逗号（,）分隔的IP网段
  spec.config.proxyConfig.excludeIPRanges
    string    排除拦截对外访问的地址范围，以半角英文逗号（,）分隔的IP网段
  spec.config.proxyConfig.excludeOutboundPorts
    string    排除拦截对外访问端口，以半角英文逗号（,）分隔的出站端口列表
  spec.config.proxyConfig.excludeInboundPorts
    string    排除拦截访问服务的端口，以半角英文逗号（,）分隔的入站端口列表
  spec.config.proxyConfig.includeOutboundPorts
    string    拦截对外访问端口，以半角英文逗号（,）分隔的出站端口列表
  spec.config.proxyConfig.includeInboundPorts
    string    拦截访问服务的端口，以半角英文逗号（,）分隔的入站端口列表
  spec.config.telemetryConfig.metrics.aom.[N].instanceID
    string    AOM实例ID。
  spec.config.telemetryConfig.accessLogging.lts.[N].logGroupID
    string    AccessLog日志组ID
  spec.config.telemetryConfig.accessLogging.lts.[N].logStreamID
    string    AccessLog输出日志流ID
  spec.config.telemetryConfig.tracing.randomSamplingPercentage
    number    tracing采样率
  spec.config.telemetryConfig.tracing.defaultProviders.[N]
    array<string>    tracing默认上报的provider名称，必须与extensionProviders中的name字段匹配，或使用ASM预设的provider "apm-otel"。
    如果使用"apm-otel"，需确认当前region已支持APM2.0且网格版本大于1.18。
  spec.config.telemetryConfig.tracing.extensionProviders.[N].name
    string    provider实例name
  spec.config.telemetryConfig.tracing.extensionProviders.[N].zipkin.service
    string    zipkin服务地址
  spec.config.telemetryConfig.tracing.extensionProviders.[N].zipkin.port
    integer    zipkin服务端口
  status.phase
    string    网格状态，取值如下
    - Running：运行中，表示网格处于正常运行状态
    - Creating：创建中，表示网格正处于创建过程中
    - CreateFailed：创建失败
    - Deleting：删除中，表示网格正处于删除过程中
    - DeleteFailed：删除失败
    - Upgrading：升级中，表示网格正处于升级过程中
    - UpgradeFailed：升级失败
    - RollingBack：回滚中，表示网格正处于回滚过程中
    - RollbackFailed：回滚失败
  status.updateTimestamp
    string    网格更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v1",
  "kind": "Mesh",
  "metadata": {
    "creationTimestamp": "2025-04-10T07:48:37Z",
    "name": "mesh-test-api",
    "uid": "a1efdc3e-xxxx-xxxx-xxxx-94bef433347e"
  },
  "spec": {
    "config": {
      "proxyConfig": {
        "includeIPRanges": "10.247.0.0/16"
      },
      "telemetryConfig": {
        "accessLogging": {
          "lts": [
            {
              "logGroupID": "b884eaeb-xxxx-xxxx-xxxx-f442de73c392",
              "logStreamID": "362e11e8-xxxx-xxxx-xxxx-0afdc68da7d2"
            }
          ]
        },
        "metrics": {
          "aom": [
            {
              "instanceID": "602a5b7e-xxxx-xxxx-xxxx-4268c35b0424"
            }
          ]
        },
        "tracing": {
          "defaultProviders": [
            "zipkin"
          ],
          "extensionProviders": [
            {
              "name": "zipkin",
              "zipkin": {
                "port": 9411,
                "service": "zipkin.monitoring.svc.cluster.local"
              }
            }
          ],
          "randomSamplingPercentage": 1
        }
      }
    },
    "extendParams": {
      "clusters": [
        {
          "clusterID": "cb0ef541-xxxx-xxxx-xxxx-0255ac1001b7"
        }
      ]
    },
    "type": "InCluster",
    "version": "1.18.7-r5"
  },
  "status": {
    "phase": "Creating"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "string",
  "errorMsg": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "errorCode": "string",
  "errorMsg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errorCode": "string",
  "errorMsg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
