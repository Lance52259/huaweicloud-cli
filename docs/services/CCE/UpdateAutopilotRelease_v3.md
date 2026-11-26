# UpdateAutopilotRelease

更新指定模板实例

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /autopilot/cam/v3/clusters/{{cluster_id}}/namespace/{{namespace}}/releases/{{name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --name
    required    string    path    **参数解释：**
    模板实例名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --namespace
    required    string    path    **参数解释：**
    模板实例所在的命名空间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --show_resources
    optional    string    query    **参数解释：**
    是否展示模板实例的资源信息。
    **约束限制：**
    不涉及
    **取值范围：**
    指定为“true”时展示模板实例的资源信息，不指定该参数时默认不展示。
    **默认取值：**
    无
  --action
    required    string    body    **参数解释：**
    更新操作，升级为upgrade，回退为rollback
    **约束限制：**
    不涉及
    **取值范围：**
    - upgrade：升级
    - rollback：回退
    
    **默认取值：**
    不涉及
  --chart_id
    required    string    body    **参数解释：**
    模板ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --parameters.dry_run
    optional    boolean    body    **参数解释：**
    开启后，仅验证模板参数，不进行安装
    **约束限制：**
    不涉及
    **取值范围：**
    - true：仅验证
    - false：正常安装
    
    **默认取值：**
    false
  --parameters.include_hooks
    optional    boolean    body    **参数解释：**
    更新或者删除时启用hooks
    **约束限制：**
    不涉及
    **取值范围：**
    - true：启用hooks
    - false：不启用hooks
    
    **默认取值：**
    false
  --parameters.name_template
    optional    string    body    **参数解释：**
    实例名称模板
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --parameters.no_hooks
    optional    boolean    body    **参数解释：**
    安装时是否禁用hooks
    **约束限制：**
    不涉及
    **取值范围：**
    - true：禁用hooks
    - false：不禁用hooks
    
    **默认取值：**
    false
  --parameters.recreate
    optional    boolean    body    **参数解释：**
    模板实例更新时是否重建实例，该字段仅在更新指定模板实例时生效
    **约束限制：**
    不涉及
    **取值范围：**
    - true：重建实例
    - false：不重建实例
    
    **默认取值：**
    false
  --parameters.release_version
    optional    integer    body    **参数解释：**
    回滚实例的版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --parameters.replace
    optional    boolean    body    **参数解释：**
    模板实例更新时是否保留values，该字段仅在更新指定模板实例时生效
    **约束限制：**
    不涉及
    **取值范围：**
    - true：保留values
    - false：不保留values
    
    **默认取值：**
    false
  --parameters.reset_values
    optional    boolean    body    **参数解释：**
    模板实例更新时是否重置values，该字段仅在更新指定模板实例时生效
    **约束限制：**
    不涉及
    **取值范围：**
    - true：重置values
    - false：不重置values
    
    **默认取值：**
    false
  --values.imagePullPolicy
    optional    string    body    **参数解释：**
    镜像拉取策略
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --values.imageTag
    optional    string    body    **参数解释：**
    镜像标签
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE UpdateAutopilotRelease/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdateAutopilotRelease/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "upgrade",
    "chart_id": "af4b699e-018c-11ec-b8b0-0255ac100b05",
    "parameters": {
      "dry_run": false,
      "include_hooks": false,
      "name_template": "string",
      "no_hooks": false,
      "recreate": false,
      "release_version": 1,
      "replace": false,
      "reset_values": false
    },
    "values": {
      "imagePullPolicy": "IfNotPresent",
      "imageTag": "v2"
    }
  },
  "path": {
    "cluster_id": "value",
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "show_resources": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE UpdateAutopilotRelease/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  chart_name
    string    **参数解释：**
    模板名称
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  chart_public
    boolean    **参数解释：**
    是否公开模板
    **约束限制：**
    不涉及
    **取值范围：**
    - true：公开模板
    - false：不公开模板
    
    **默认取值：**
    false
  chart_version
    string    **参数解释：**
    模板版本
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  cluster_id
    string    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  cluster_name
    string    **参数解释：**
    集群名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  create_at
    string    **参数解释：**
    创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  description
    string    **参数解释：**
    模板实例描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    模板实例名称
    **约束限制：**
    由小写字母开头，中间由小写字母、数字和中划线(-)组成，以小写字母或数字结尾
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  namespace
    string    **参数解释：**
    模板实例所在的命名空间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  parameters
    string    **参数解释：**
    模板实例参数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  resources
    string    **参数解释：**
    模板实例需要的资源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
    string    **参数解释：**
    模板实例状态
    **约束限制：**
    不涉及
    **取值范围：**
    - DEPLOYED：已部署，表示模板实例处于正常状态
    - DELETED：已删除，表示模板实例已经被删除
    - FAILED：失败，表示模板实例部署失败
    - DELETING：删除中，表示模板实例正处于删除过程中
    - PENDING_INSTALL：待安装，表示模板正在等待安装
    - PENDING_UPGRADE：待升级，表示模板正在等待升级
    - PENDING_ROLLBACK：待回滚，表示模板正在等待回滚
    - UNKNOWN：未知，表示模板状态异常，可尝试手动删除后重新安装
    
    **默认取值：**
    不涉及
  status_description
    string    **参数解释：**
    模板实例状态描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  update_at
    string    **参数解释：**
    更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  values
    string    **参数解释：**
    模板实例的值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  version
    integer    **参数解释：**
    模板实例版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
