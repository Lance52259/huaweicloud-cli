# ListRepos

获取仓库源列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/configsets/repos`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    query    集群id
  --limit
    optional    integer    query    分页获取列表时，页的大小，默认为-1
  --offset
    optional    integer    query    分页获取列表时，起始偏移量，默认为0
  --order
    optional    string    query    分页获取列表时，排序方向，支持desc和asc，默认desc：
    - desc：降序排序
    - asc：升序排序
  --order_by
    optional    string    query    分页获取列表时，排序参数，支持create_at和update_at，默认create_at：
    - create_at：按创建时间排序
    - update_at：按更新时间排序
```

## 请求示例

1. 执行 `hcloud UCS ListRepos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ListRepos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "clusterid": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud UCS ListRepos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].uid
    string    仓库的唯一标识符
  items.[N].name
    string    仓库名称
  items.[N].repoType
    string    仓库类型，包括Bucket、HelmChart、GitRepository、HelmRepository，目前仅支持GitRepository
  items.[N].namespace
    string    命名空间
  items.[N].gitRepository.metadata.name
    string    仓库名称
  items.[N].gitRepository.metadata.namespace
    string    所属命名空间
  items.[N].gitRepository.metadata.uid
    string    唯一标识符
  items.[N].gitRepository.metadata.resourceVersion
    string    资源的内部版本标识，用于并发控制
  items.[N].gitRepository.metadata.generation
    integer    资源的期望状态的代数，每次修改spec会自增
  items.[N].gitRepository.metadata.creationTimestamp
    string    创建时间
  items.[N].gitRepository.metadata.finalizers.[N]
    array<string>    删除前需要执行的清理操作
  items.[N].gitRepository.metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].gitRepository.metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].gitRepository.metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].gitRepository.metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].gitRepository.metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].gitRepository.metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].gitRepository.spec.url
    string    Git仓库地址
  items.[N].gitRepository.spec.ref.branch
    string    用于指定要检出的Git分支。如果未定义其他字段，则默认检出'master'分支。
  items.[N].gitRepository.spec.secretRef.name
    string    被引用资源的名称
  items.[N].gitRepository.spec.interval
    string    周期性检查仓库更新的时间间隔，格式如 "1m" 表示1分钟
  items.[N].gitRepository.spec.timeout
    string    Git 操作（如克隆）的超时时间，默认60秒
  items.[N].gitRepository.status.observedGeneration
    integer    控制器上次处理的GitRepository版本号
  items.[N].gitRepository.status.conditions.[N]
    array<object>    GitRepository当前的条件集合，用于表示对象的不同状态
  items.[N].gitRepository.status.artifact.path
    string    制品的相对文件路径
  items.[N].gitRepository.status.artifact.url
    string    HTTP地址，可通过该地址下载或访问制品内容
  items.[N].gitRepository.status.artifact.revision
    string    版本标识符
  items.[N].gitRepository.status.artifact.digest
    string    文件摘要，格式为 <算法>:<校验值>
  items.[N].gitRepository.status.artifact.lastUpdateTime
    string    最后更新时间
  items.[N].gitRepository.status.artifact.size
    integer    文件大小（以字节为单位）
  items.[N].repoStatus
    string    仓库状态，包括Health、Failed、Unknown、Progressing
  items.[N].clusterInfo.clusterID
    string    集群ID
  items.[N].clusterInfo.clusterName
    string    集群名称
  items.[N].clusterInfo.clusterPath
    string    集群路径
  items.[N].secretInfo.authMode
    string    使用的认证模式
  items.[N].secretInfo.secret
    object    存储了实际认证凭据的Secret
  total
    integer    所有页的结果的总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "clusterInfo": {},
      "gitRepository": {
        "metadata": {
          "creationTimestamp": "2023-03-16T07:58:56Z",
          "finalizers": [
            "finalizers.fluxcd.io"
          ],
          "generation": 1,
          "managedFields": [
            {
              "apiVersion": "source.toolkit.fluxcd.io/v1beta2",
              "fieldsType": "FieldsV1",
              "fieldsV1": {
                "f:spec": {
                  ".": {},
                  "f:gitImplementation": {},
                  "f:interval": {},
                  "f:ref": {
                    ".": {},
                    "f:branch": {}
                  },
                  "f:secretRef": {
                    ".": {},
                    "f:name": {}
                  },
                  "f:timeout": {},
                  "f:url": {}
                }
              },
              "manager": "Go-http-client",
              "operation": "Update",
              "time": "2023-03-16T07:58:56Z"
            },
            {
              "apiVersion": "source.toolkit.fluxcd.io/v1beta2",
              "fieldsType": "FieldsV1",
              "fieldsV1": {
                "f:metadata": {
                  "f:finalizers": {
                    ".": {},
                    "v:\"finalizers.fluxcd.io\"": {}
                  }
                },
                "f:status": {
                  "f:conditions": {}
                }
              },
              "manager": "source-controller",
              "operation": "Update",
              "time": "2023-03-16T07:59:12Z"
            }
          ],
          "name": "official-podinfo-repo-06",
          "namespace": "default",
          "resourceVersion": "726499",
          "uid": "2ee7be10-8a01-4f10-ae85-e84dd46146eb"
        },
        "spec": {
          "interval": "1m0s",
          "ref": {
            "branch": "master"
          },
          "secretRef": {
            "name": "https-ca-credentials"
          },
          "timeout": "1m0s",
          "url": "https://github.com/GitHubxsy/podinfo"
        },
        "status": {
          "conditions": [
            {
              "lastTransitionTime": "2023-03-16T07:58:56Z",
              "message": "no artifact for resource in storage",
              "observedGeneration": 1,
              "reason": "NoArtifact",
              "status": "True",
              "type": "Reconciling"
            },
            {
              "lastTransitionTime": "2023-03-16T08:14:23Z",
              "message": "failed to checkout and determine revision: unable to fetch-connect to remote 'https://github.com/GitHubxsy/podinfo': Get \"https://github.com/GitHubxsy/podinfo/info/refs?service=git-upload-pack\": dial tcp: lookup github.com on 10.247.3.10:53: read udp 172.17.0.16:60193-\u003e10.247.3.10:53: i/o timeout",
              "observedGeneration": 1,
              "reason": "GitOperationFailed",
              "status": "False",
              "type": "Ready"
            },
            {
              "lastTransitionTime": "2023-03-16T08:14:23Z",
              "message": "failed to checkout and determine revision: unable to fetch-connect to remote 'https://github.com/GitHubxsy/podinfo': Get \"https://github.com/GitHubxsy/podinfo/info/refs?service=git-upload-pack\": dial tcp: lookup github.com on 10.247.3.10:53: read udp 172.17.0.16:60193-\u003e10.247.3.10:53: i/o timeout",
              "observedGeneration": 1,
              "reason": "GitOperationFailed",
              "status": "True",
              "type": "FetchFailed"
            }
          ],
          "observedGeneration": -1
        }
      },
      "name": "official-podinfo-repo-06",
      "namespace": "default",
      "repoType": "GitRepository",
      "secretInfo": {}
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
