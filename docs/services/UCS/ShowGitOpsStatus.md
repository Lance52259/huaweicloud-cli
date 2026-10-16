# ShowGitOpsStatus

获取gitops启用进展

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clusters/{{clusterid}}/gitops`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群id
```

## 请求示例

```bash
hcloud UCS ShowGitOpsStatus --cli-profile=profileName --clusterid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.resourceVersion
    string    服务器内部版本标识符
  metadata.continue
    string    表示当前请求返回的结果是否还有下一页数据
  metadata.remainingItemCount
    string    表示在当前响应之后，列表中还有多少项未被包含进来
  items.[N].metadata.uid
    string    资源ID
  items.[N].metadata.name
    string    资源名称
  items.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  items.[N].metadata.namespace
    string    命名空间
  items.[N].metadata.labels.{*}
    string    标签
  items.[N].metadata.annotations.{*}
    string    注解
  items.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].metadata.resourceVersion
    string    资源内部版本
  items.[N].metadata.generation
    string    资源期望状态的代数
  items.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  items.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  items.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  items.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  items.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  items.[N].spec.volumes.[N]
    array<object>    定义 Pod 可以挂载的存储卷列表
  items.[N].spec.containers.[N]
    array<object>    Pod中的主要容器列表
  items.[N].spec.restartPolicy
    string    容器失败后的重启策略
  items.[N].spec.terminationGracePeriodSeconds
    integer    容器终止前的优雅退出时间
  items.[N].spec.activeDeadlineSeconds
    integer    Pod在节点上的最大存活时间
  items.[N].spec.dnsPolicy
    string    DNS策略
  items.[N].spec.nodeSelector.{*}
    string    节点选择器，用于指定Pod可以调度到哪些节点
  items.[N].spec.serviceAccountName
    string    运行此Pod所使用的ServiceAccount名称
  items.[N].spec.serviceAccount
    string    提供向后兼容的旧版ServiceAccount字段
  items.[N].spec.automountServiceAccountToken
    boolean    是否自动挂载ServiceAccount的令牌
  items.[N].spec.nodeName
    string    指定Pod应该调度到的节点
  items.[N].spec.securityContext
    object    Pod级别的安全上下文
  items.[N].spec.schedulerName
    string    指定使用的调度器
  items.[N].spec.tolerations.[N].key
    string    表示要容忍的污点键名
  items.[N].spec.tolerations.[N].operator
    string    定义Key与Value之间的关系，可选值为Exists或Equal，默认为Equal
  items.[N].spec.tolerations.[N].value
    string    表示要匹配的污点值，当Operator为Exists时，Value应为空
  items.[N].spec.tolerations.[N].effect
    string    指定要匹配的污点效果，可选值为 NoSchedule、PreferNoSchedule或NoExecute，如果为空，表示匹配所有效果
  items.[N].spec.tolerations.[N].tolerationSeconds
    integer    仅对NoExecute效果有效，表示Pod能容忍污点的时间
  items.[N].spec.priority
    integer    Pod 的优先级
  items.[N].spec.enableServiceLinks
    boolean    服务信息是否注入到Pod的环境变量中
  items.[N].spec.preemptionPolicy
    string    抢占优先级策略
  items.[N].status.phase
    string    表示Pod的生命周期状态，有 5 种取值：
    - Pending：Pod 已被接受但尚未完全就绪
    - Running：Pod 已绑定到节点且至少有一个容器在运行
    - Succeeded：Pod 中所有容器都已成功终止，且不会被重启
    - Failed：Pod 中至少一个容器失败终止
    - Unknown：无法获取 Pod 状态
  items.[N].status.hostIP
    string    Pod所在主机的IP地址
  items.[N].status.startTime
    string    记录Pod被Kubelet认可的时间
  items.[N].status.containerStatuses.[N].name
    string    容器的唯一名称
  items.[N].status.containerStatuses.[N].state
    object    当前容器状态
  items.[N].status.containerStatuses.[N].lastState
    string    上次终止时的状态
  items.[N].status.containerStatuses.[N].ready
    boolean    容器是否通过就绪检查
  items.[N].status.containerStatuses.[N].restartCount
    integer    容器重启次数
  items.[N].status.containerStatuses.[N].image
    string    容器运行的镜像名称
  items.[N].status.containerStatuses.[N].imageID
    string    容器运行的镜像ID
  items.[N].status.containerStatuses.[N].started
    string    容器是否已经成功启动并进入稳定运行阶段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "metadata": {
        "annotations": {
          "prometheus.io/port": "8080",
          "prometheus.io/scrape": "true"
        },
        "creationTimestamp": "2025-11-05T03:48:06Z",
        "generateName": "source-controller-97bdcd8cf-",
        "labels": {
          "app": "source-controller",
          "pod-template-hash": "97bdcd8cf",
          "release": "cceaddon-flux"
        },
        "managedFields": [
          {
            "apiVersion": "v1",
            "fieldsType": "FieldsV1",
            "manager": "kube-controller-manager",
            "operation": "Update",
            "time": "2025-11-05T03:48:06Z"
          },
          {
            "apiVersion": "v1",
            "fieldsType": "FieldsV1",
            "manager": "kubelet",
            "operation": "Update",
            "time": "2025-11-05T03:48:06Z"
          }
        ],
        "name": "source-controller-97bdcd8cf-5fs52",
        "namespace": "flux-system",
        "ownerReferences": [
          {
            "apiVersion": "apps/v1",
            "blockOwnerDeletion": true,
            "controller": true,
            "kind": "ReplicaSet",
            "name": "source-controller-97bdcd8cf",
            "uid": "4093b4f6-97db-41a7-9bc9-2855f12418a9"
          }
        ],
        "resourceVersion": "5273585",
        "uid": "590c9359-5812-49f2-9dd2-779ba0737f4b"
      },
      "spec": {
        "automountServiceAccountToken": true,
        "containers": [],
        "dnsPolicy": "ClusterFirst",
        "enableServiceLinks": true,
        "nodeName": "192.168.0.138",
        "preemptionPolicy": "PreemptLowerPriority",
        "priority": 0,
        "restartPolicy": "Always",
        "schedulerName": "default-scheduler",
        "securityContext": {
          "fsGroup": 10000,
          "runAsUser": 10000,
          "seccompProfile": {
            "type": "Unconfined"
          }
        },
        "serviceAccount": "source-controller",
        "serviceAccountName": "source-controller",
        "terminationGracePeriodSeconds": 10,
        "tolerations": [
          {
            "effect": "NoExecute",
            "key": "node.kubernetes.io/not-ready",
            "operator": "Exists",
            "tolerationSeconds": 300
          },
          {
            "effect": "NoExecute",
            "key": "node.kubernetes.io/unreachable",
            "operator": "Exists",
            "tolerationSeconds": 300
          }
        ],
        "volumes": []
      },
      "status": {
        "containerStatuses": [
          {
            "image": "xxxxxx",
            "imageID": "",
            "lastState": {},
            "name": "manager",
            "ready": false,
            "started": false,
            "state": {
              "waiting": {
                "reason": "ContainerCreating"
              }
            }
          }
        ],
        "hostIP": "192.168.0.138",
        "phase": "Pending",
        "startTime": "2025-11-05T03:48:06Z"
      }
    }
  ],
  "metadata": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
