# SyncNode

该API用于同步节点。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v2/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/{{node_id}}/sync`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --node_id
    required    string    path    **参数解释**：
    节点ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CCE SyncNode/v3 --cli-profile=profileName --project_id=value --cluster_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**：
    固定值"Sync node success"，表示同步节点成功。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"\"Sync node success\""
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
