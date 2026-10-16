# ShowClusterAccessInfo

该API接口用于获取集群接入信息；传入的cluster ID必须符合k8s UUID的格式规则；同时需要用户有对应集群证书的获取权限，否则会鉴权失败；agent证书只可以下载一次。仅用于获取三方集群的集群接入信息，CCE集群不从该接口获取，如果传入CCE集群ID，返回码为400

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clusters/{{clusterid}}/accessinfo`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群ID
  --region
    optional    string    query    接入region，私网接入的集群必填
  --vpcendpoint
    optional    string    query    VPC终端节点的IP地址。私网接入的集群必填，且必须是打通线下集群的VPC终端节点。
    
    创建VPC终端节点及查询IP地址的方法请参见[创建终端节点](https://support.huaweicloud.com/usermanual-ucs/ucs_01_0336.html#section2)。
```

## 请求示例

```bash
hcloud UCS ShowClusterAccessInfo --cli-profile=profileName --clusterid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
