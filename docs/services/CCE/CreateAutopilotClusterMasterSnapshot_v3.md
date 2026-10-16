# CreateAutopilotClusterMasterSnapshot

集群备份

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3.1/projects/{{project_id}}/clusters/{{cluster_id}}/operation/snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
```

## 请求示例

```bash
hcloud CCE CreateAutopilotClusterMasterSnapshot/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uid
    string    **参数解释：**
    任务ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.apiVersion
    string    **参数解释：**
    API版本，默认为v3.1
    **约束限制：**
    不涉及
    **取值范围：**
    - v3.1
    
    **默认取值：**
    v3.1
  metadata.kind
    string    **参数解释：**
    任务类型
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
  "metadata": {
    "apiVersion": "v3.1",
    "kind": "Snapshot"
  },
  "uid": "15376f1b-daa6-4e2d-96a6-e9d5d7caeaa2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
