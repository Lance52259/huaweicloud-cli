# ListAutopilotReleases

获取模板实例列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/cam/v3/clusters/{{cluster_id}}/releases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --chart_id
    optional    string    query    **参数解释：**
    模板ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --namespace
    optional    string    query    **参数解释：**
    模板对应的命名空间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CCE ListAutopilotReleases/v3 --cli-profile=profileName --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].chart_name
    string    **参数解释：**
    模板名称
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].chart_public
    boolean    **参数解释：**
    是否公开模板
    **约束限制：**
    不涉及
    **取值范围：**
    - true：公开模板
    - false：不公开模板
    
    **默认取值：**
    false
  [N].chart_version
    string    **参数解释：**
    模板版本
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].cluster_id
    string    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].cluster_name
    string    **参数解释：**
    集群名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].create_at
    string    **参数解释：**
    创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].description
    string    **参数解释：**
    模板实例描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].name
    string    **参数解释：**
    模板实例名称
    **约束限制：**
    由小写字母开头，中间由小写字母、数字和中划线(-)组成，以小写字母或数字结尾
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].namespace
    string    **参数解释：**
    模板实例所在的命名空间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].parameters
    string    **参数解释：**
    模板实例参数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].resources
    string    **参数解释：**
    模板实例需要的资源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].status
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
  [N].status_description
    string    **参数解释：**
    模板实例状态描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].update_at
    string    **参数解释：**
    更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].values
    string    **参数解释：**
    模板实例的值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].version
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
[
  "string"
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
