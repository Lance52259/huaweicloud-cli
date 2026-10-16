# DeleteTaurusDbNodeProcesses

终止TaurusDB节点中指定的用户会话线程，执行时将排除传入的内部会话线程。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/processes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    path    **参数解释**：
    
    节点ID，此参数是节点的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --processes.[N]
    required    array<integer>    body    **参数解释**：
    
    待终止用户会话线程ID列表。
    
    通过查询节点用户会话线程接口，或show processlist命令获取。
```

## 请求示例

1. 执行 `hcloud GaussDB DeleteTaurusDbNodeProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB DeleteTaurusDbNodeProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "processes": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB DeleteTaurusDbNodeProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  processes_killed.[N]
    array<integer>    **参数解释**：
    
    已终止的用户会话线程ID列表。
  processes_not_found.[N]
    array<integer>    **参数解释**：
    
    不存在的用户会话线程ID列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "processes_killed": [
    2075425,
    2075426
  ],
  "processes_not_found": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
