# UpdateNodePoolConfiguration

该API用于修改CCE服务下指定节点池配置参数的值。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/configuration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --nodepool_id
    required    string    path    **参数解释：**
    节点池ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制：**
    不涉及
    **取值范围：**
    - 节点池ID：修改指定节点池配置管理参数
    - master：修改集群配置中心的配置管理参数
    
    **默认取值：**
    不涉及
  --apiVersion
    required    string    body    **参数解释：**
    API版本，固定值**v3**
    **约束限制：**
    固定值
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  --kind
    required    string    body    **参数解释：**
    API类型，固定值**Configuration**
    **约束限制：**
    固定值
    **取值范围：**
    - Configuration
    
    **默认取值：**
    Configuration
  --metadata.name
    required    string    body    **参数解释：**
    Configuration名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --metadata.labels.{*}
    optional    string    body    **参数解释：**
    Configuration标签，key/value对格式。
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    示例："foo": "bar"
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.packages.[N].configurations.[N].name
    optional    string    body    **参数解释：**
    组件配置参数名称。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.packages.[N].configurations.[N].value
    optional    object    body    **参数解释：**
    组件配置参数值。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.packages.[N].name
    optional    string    body    **参数解释：**
    组件名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpdateNodePoolConfiguration/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdateNodePoolConfiguration/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "labels": {
        "{*}": "value"
      },
      "name": "value"
    },
    "spec": {
      "packages": [
        {
          "configurations": [
            {
              "name": "value",
              "value": "value"
            }
          ],
          "name": "value"
        }
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE UpdateNodePoolConfiguration/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释：**
    API版本，固定值**v3**
    **约束限制：**
    固定值
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  kind
    string    **参数解释：**
    API类型，固定值**Configuration**
    **约束限制：**
    固定值
    **取值范围：**
    - Configuration
    
    **默认取值：**
    Configuration
  metadata.name
    string    **参数解释：**
    Configuration名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.labels.{*}
    string    **参数解释：**
    Configuration标签，key/value对格式。
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    示例："foo": "bar"
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.packages.[N].name
    string    **参数解释：**
    组件名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.packages.[N].configurations.[N].name
    string    **参数解释：**
    组件配置参数名称。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.packages.[N].configurations.[N].value
    object    **参数解释：**
    组件配置参数值。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
    object    **参数解释：**
    Configuration的状态信息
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
{
  "apiVersion": "v3",
  "kind": "Configuration",
  "metadata": {
    "labels": {
      "nodepool_id": "61de338d-a1f9-11ed-8891-0255ac100036"
    },
    "name": "configuration"
  },
  "spec": {
    "packages": [
      {
        "configurations": [
          {
            "name": "event-rate-limit-qps",
            "value": 200
          },
          {
            "name": "support-overload",
            "value": false
          }
        ],
        "name": "kube-apiserver"
      },
      {
        "configurations": [
          {
            "name": "kube-api-qps",
            "value": 100
          },
          {
            "name": "default-scheduler",
            "value": "kube-scheduler"
          }
        ],
        "name": "kube-scheduler"
      }
    ]
  },
  "status": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
