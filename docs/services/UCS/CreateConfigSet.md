# CreateConfigSet

创建配置集合

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/configsets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    配置集合的名称
  --namespace
    required    string    body    命名空间
  --bucketSpec
    optional    object    body    对象存储桶的基本信息
  --clusterInfo.clusterID
    optional    string    body    集群ID
  --clusterInfo.clusterName
    optional    string    body    集群名称
  --clusterInfo.clusterPath
    optional    string    body    集群路径
  --configSetType
    optional    string    body    配置集合的类型
  --gitRepositorySpec.interval
    optional    string    body    周期性检查仓库更新的时间间隔，格式如 "1m" 表示1分钟
  --gitRepositorySpec.ref.branch
    optional    string    body    用于指定要检出的Git分支。如果未定义其他字段，则默认检出'master'分支。
  --gitRepositorySpec.secretRef.name
    optional    string    body    被引用资源的名称
  --gitRepositorySpec.timeout
    optional    string    body    Git 操作（如克隆）的超时时间，默认60秒
  --gitRepositorySpec.url
    optional    string    body    Git仓库地址
  --helmChartSpec
    optional    object    body    Helm Chart源基本信息
  --helmRepositorySpec
    optional    object    body    Helm仓库基本信息
  --kustomizationSpec.interval
    optional    string    body    用于指定控制器执行 Kustomization同步与校验的时间间隔
  --kustomizationSpec.path
    optional    string    body    kustomization.yaml文件的路径
  --kustomizationSpec.prune
    optional    boolean    body    是否启用垃圾回收功能
  --kustomizationSpec.sourceRef.kind
    optional    string    body    被引用资源的类型，必须为 OCIRepository、GitRepository或Bucket
  --kustomizationSpec.sourceRef.name
    optional    string    body    被引用资源的名称
  --kustomizationSpec.targetNamespace
    optional    string    body    用于设置或覆盖kustomization.yaml文件中的命名空间
  --kustomizationSpec.timeout
    optional    string    body    用于定义验证、应用和健康检查操作的超时
  --repoName
    optional    string    body    源代码仓库名称
  --secretInfo.authMode
    optional    string    body    使用的认证模式
  --secretInfo.secret
    optional    object    body    存储了实际认证凭据的Secret
```

## 请求示例

1. 执行 `hcloud UCS CreateConfigSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateConfigSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucketSpec": "value",
    "clusterInfo": {
      "clusterID": "value",
      "clusterName": "value",
      "clusterPath": "value"
    },
    "configSetType": "value",
    "gitRepositorySpec": {
      "interval": "value",
      "ref": {
        "branch": "value"
      },
      "secretRef": {
        "name": "value"
      },
      "timeout": "value",
      "url": "value"
    },
    "helmChartSpec": "value",
    "helmRepositorySpec": "value",
    "kustomizationSpec": {
      "interval": "value",
      "path": "value",
      "prune": true,
      "sourceRef": {
        "kind": "value",
        "name": "value"
      },
      "targetNamespace": "value",
      "timeout": "value"
    },
    "name": "value",
    "namespace": "value",
    "repoName": "value",
    "secretInfo": {
      "authMode": "value",
      "secret": "value"
    }
  }
}
```

```bash
hcloud UCS CreateConfigSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    配置集合ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "uid": "7e1b45ef-84ab-4604-9a49-c9cba87cb1cd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
