# ListMeshes

该API用于获取用户所有网格的详细信息

- 云服务：ASM（ASM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/meshes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ASM ListMeshes --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    API版本，固定值“v1”，该值不可修改
  kind
    string    API类型，固定值“MeshList”，该值不可修改
  items.[N].apiVersion
    string    API版本，固定值“v1”，该值不可修改
  items.[N].kind
    string    API类型，固定值“Mesh”或“mesh”，该值不可修改
  items.[N].metadata.name
    string    网格名称。
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-64位，且不能以中划线(-)结尾
  items.[N].metadata.uid
    string    网格ID，资源唯一标识，创建成功后自动生成，填写无效
  items.[N].metadata.annotations.{*}
    string    网格注解，由key/value组成：
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
  items.[N].metadata.labels.{*}
    string    网格标签，由key/value组成：
    
    
    ```
    
    "labels": {
       "key1" : "value1",
       "key2" : "value2"
    }
    
    ```
  items.[N].metadata.creationTimestamp
    string    网格创建时间
  items.[N].spec.type
    string    网格类型。
    取值范围：
    - InCluster: 集群内控制平面形态，基础版网格取值为InCluster。目前仅支持该类型。
  items.[N].spec.version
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
  items.[N].spec.extendParams.clusters.[N].clusterID
    string    集群ID，资源唯一标识，通过该ID查询需要添加的集群
  items.[N].spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.key
    string    Key值
  items.[N].spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.operator
    string    操作符，仅支持取值"In"
  items.[N].spec.extendParams.clusters.[N].injection.namespaces.fieldSelector.values.[N]
    array<string>    Value值
  items.[N].spec.extendParams.clusters.[N].installation.nodes.fieldSelector.key
    string    Key值
  items.[N].spec.extendParams.clusters.[N].installation.nodes.fieldSelector.operator
    string    操作符，仅支持取值"In"
  items.[N].spec.extendParams.clusters.[N].installation.nodes.fieldSelector.values.[N]
    array<string>    Value值
  items.[N].spec.ipv6Enable
    boolean    网格是否支持IPV6
  items.[N].spec.tags.[N].key
    string    Key值。
    
    不能为空，最多支持128个字符
    
    可用UTF-8格式表示的汉字、字母、数字和空格
    
    支持部分特殊字符：_.:/=+-@
    
    不能以"_sys_"开头
  items.[N].spec.tags.[N].value
    string    Value值。
    
    可以为空但不能缺省，最多支持255个字符
    
    可用UTF-8格式表示的汉字、字母、数字和空格
    
    支持部分特殊字符：_.:/=+-@
  items.[N].spec.config.proxyConfig.includeIPRanges
    string    拦截对外访问的地址范围，以半角英文逗号（,）分隔的IP网段
  items.[N].spec.config.proxyConfig.excludeIPRanges
    string    排除拦截对外访问的地址范围，以半角英文逗号（,）分隔的IP网段
  items.[N].spec.config.proxyConfig.excludeOutboundPorts
    string    排除拦截对外访问端口，以半角英文逗号（,）分隔的出站端口列表
  items.[N].spec.config.proxyConfig.excludeInboundPorts
    string    排除拦截访问服务的端口，以半角英文逗号（,）分隔的入站端口列表
  items.[N].spec.config.proxyConfig.includeOutboundPorts
    string    拦截对外访问端口，以半角英文逗号（,）分隔的出站端口列表
  items.[N].spec.config.proxyConfig.includeInboundPorts
    string    拦截访问服务的端口，以半角英文逗号（,）分隔的入站端口列表
  items.[N].spec.config.telemetryConfig.metrics.aom.[N].instanceID
    string    AOM实例ID。
  items.[N].spec.config.telemetryConfig.accessLogging.lts.[N].logGroupID
    string    AccessLog日志组ID
  items.[N].spec.config.telemetryConfig.accessLogging.lts.[N].logStreamID
    string    AccessLog输出日志流ID
  items.[N].spec.config.telemetryConfig.tracing.randomSamplingPercentage
    number    tracing采样率
  items.[N].spec.config.telemetryConfig.tracing.defaultProviders.[N]
    array<string>    tracing默认上报的provider名称，必须与extensionProviders中的name字段匹配，或使用ASM预设的provider "apm-otel"。
    如果使用"apm-otel"，需确认当前region已支持APM2.0且网格版本大于1.18。
  items.[N].spec.config.telemetryConfig.tracing.extensionProviders.[N].name
    string    provider实例name
  items.[N].spec.config.telemetryConfig.tracing.extensionProviders.[N].zipkin.service
    string    zipkin服务地址
  items.[N].spec.config.telemetryConfig.tracing.extensionProviders.[N].zipkin.port
    integer    zipkin服务端口
  items.[N].status.phase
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
  items.[N].status.updateTimestamp
    string    网格更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "items": [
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
        "phase": "Running",
        "updateTimestamp": "2025-04-10T07:58:43Z"
      }
    }
  ],
  "kind": "MeshList"
}
```
### 错误响应示例（HTTP 400）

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
