# UpdateConfigSet

仅更新配置集合，不更新仓库源

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/configsets/{{configsetid}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud UCS UpdateConfigSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateConfigSet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "helmReleaseSpec": {},
    "kustomizationSpec": {
      "interval": "string",
      "path": "string",
      "prune": true,
      "sourceRef": {
        "kind": "string",
        "name": "string"
      },
      "targetNamespace": "string",
      "timeout": "string"
    },
    "name": "string",
    "namespace": "string"
  },
  "path": {
    "configsetid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS UpdateConfigSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
