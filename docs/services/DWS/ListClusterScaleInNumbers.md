# ListClusterScaleInNumbers

查询合适的缩容数。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/shrink-numbers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --logical_cluster_name
    optional    string    query    **参数解释**：
    逻辑集群名，填写该参数，表示获取逻辑集群合适的缩容节点个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListClusterScaleInNumbers --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  shrink_sequence.[N]
    array<string>    **参数解释**：
    合适的缩容数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "shrink_sequence": [
    "3",
    "7"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
