# UpdateConfigSet

仅更新配置集合，不更新仓库源

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/configsets/{{configsetid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --configsetid
    required    string    path    配置集合id
  --helmReleaseSpec
    optional    object    body    基于Helm Chart的部署配置（当前不支持HelmRelease类型）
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
  --name
    optional    string    body    配置集合的名称
  --namespace
    optional    string    body    所在命名空间
```

## 请求示例

1. 执行 `hcloud UCS UpdateConfigSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateConfigSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "helmReleaseSpec": "value",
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
    "namespace": "value"
  },
  "path": {
    "configsetid": "value"
  }
}
```

```bash
hcloud UCS UpdateConfigSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
