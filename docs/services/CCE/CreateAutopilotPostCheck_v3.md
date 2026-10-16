# CreateAutopilotPostCheck

集群升级后确认，该接口建议配合Console使用，主要用于升级步骤完成后，客户确认集群状态和业务正常后做反馈。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/postcheck`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --apiVersion
    required    string    body    **参数解释：**
    API版本，固定值"v3"，该值不可修改。
    **约束限制：**
    该值不可修改
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  --kind
    required    string    body    **参数解释：**
    API类型，固定值"PostCheckTask"，该值不可修改。
    **约束限制：**
    该值不可修改
    **取值范围：**
    - PostCheckTask
    
    **默认取值：**
    PostCheckTask
  --spec.clusterID
    optional    string    body    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterVersion
    optional    string    body    **参数解释：**
    升级前的集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.targetVersion
    optional    string    body    **参数解释：**
    当前集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    CCE支持的集群版本
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE CreateAutopilotPostCheck/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateAutopilotPostCheck/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "spec": {
      "clusterID": "value",
      "clusterVersion": "value",
      "targetVersion": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE CreateAutopilotPostCheck/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释：**
    API版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  kind
    string    **参数解释：**
    资源类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.uid
    string    **参数解释：**
    任务ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterID
    string    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterVersion
    string    **参数解释：**
    升级前的集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.targetVersion
    string    **参数解释：**
    当前集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    CCE支持的集群版本
    **默认取值：**
    不涉及
  status.phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Success：成功
    - Failed：失败
    - Error：错误
    
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "PostCheckTask",
  "metadata": {
    "uid": "e99fedf8-348c-4084-b0fd-81bf187df4e0"
  },
  "spec": {
    "clusterID": "8978deaa-1743-11ee-8e46-0255ac10004c",
    "clusterVersion": "v1.15.11-r1",
    "targetVersion": "v1.19.16-r80"
  },
  "status": {
    "phase": "Success"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
