# getAPIVersions

get available API versions

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`GET /apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCI getAPIVersions/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  groups.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  groups.[N].kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  groups.[N].name
    string    name is the name of the group.
  groups.[N].preferredVersion.groupVersion
    string    groupVersion specifies the API group and version in the form "group/version"
  groups.[N].preferredVersion.version
    string    version specifies the version in the form of "version". This is to save the clients the trouble of splitting the GroupVersion.
  groups.[N].serverAddressByClientCIDRs.[N].clientCIDR
    string    The CIDR with which clients can match their IP to figure out the server address that they should use.
  groups.[N].serverAddressByClientCIDRs.[N].serverAddress
    string    Address of this server, suitable for a client that matches the above CIDR. This can be a hostname, hostname:port, IP or IP:port.
  groups.[N].versions.[N].groupVersion
    string    groupVersion specifies the API group and version in the form "group/version"
  groups.[N].versions.[N].version
    string    version specifies the version in the form of "version". This is to save the clients the trouble of splitting the GroupVersion.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "groups": [
    {
      "name": "extensions",
      "preferredVersion": {
        "groupVersion": "extensions/v1beta1",
        "version": "v1beta1"
      },
      "versions": [
        {
          "groupVersion": "extensions/v1beta1",
          "version": "v1beta1"
        }
      ]
    },
    {
      "name": "apps",
      "preferredVersion": {
        "groupVersion": "apps/v1",
        "version": "v1"
      },
      "versions": [
        {
          "groupVersion": "apps/v1",
          "version": "v1"
        },
        {
          "groupVersion": "apps/v1beta1",
          "version": "v1beta1"
        }
      ]
    },
    {
      "name": "batch",
      "preferredVersion": {
        "groupVersion": "batch/v1",
        "version": "v1"
      },
      "versions": [
        {
          "groupVersion": "batch/v1",
          "version": "v1"
        },
        {
          "groupVersion": "batch/v1beta1",
          "version": "v1beta1"
        }
      ]
    },
    {
      "name": "rbac.authorization.k8s.io",
      "preferredVersion": {
        "groupVersion": "rbac.authorization.k8s.io/v1",
        "version": "v1"
      },
      "versions": [
        {
          "groupVersion": "rbac.authorization.k8s.io/v1",
          "version": "v1"
        }
      ]
    },
    {
      "name": "networking.cci.io",
      "preferredVersion": {
        "groupVersion": "networking.cci.io/v1beta1",
        "version": "v1beta1"
      },
      "versions": [
        {
          "groupVersion": "networking.cci.io/v1beta1",
          "version": "v1beta1"
        }
      ]
    },
    {
      "name": "image.cci.io",
      "preferredVersion": {
        "groupVersion": "image.cci.io/v1alpha1",
        "version": "v1alpha1"
      },
      "versions": [
        {
          "groupVersion": "image.cci.io/v1alpha1",
          "version": "v1alpha1"
        }
      ]
    },
    {
      "name": "kubeflow.org",
      "preferredVersion": {
        "groupVersion": "kubeflow.org/v1",
        "version": "v1"
      },
      "versions": [
        {
          "groupVersion": "kubeflow.org/v1",
          "version": "v1"
        }
      ]
    },
    {
      "name": "batch.volcano.sh",
      "preferredVersion": {
        "groupVersion": "batch.volcano.sh/v1alpha1",
        "version": "v1alpha1"
      },
      "versions": [
        {
          "groupVersion": "batch.volcano.sh/v1alpha1",
          "version": "v1alpha1"
        }
      ]
    },
    {
      "name": "metrics.k8s.io",
      "preferredVersion": {
        "groupVersion": "metrics.k8s.io/v1beta1",
        "version": "v1beta1"
      },
      "versions": [
        {
          "groupVersion": "metrics.k8s.io/v1beta1",
          "version": "v1beta1"
        }
      ]
    }
  ],
  "kind": "APIGroupList"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
