# SetDdlLogPolicy

设置指定实例的DDL下载功能的策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/ddl-log`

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
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    租户在某一project下的实例ID
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --keep_days
    required    integer    body    **参数解释**：
    
    设置DDL日志保留天数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1~30。
    
    **默认取值**：
    
    3。
  --switch_status
    required    string    body    **参数解释**：
    
    设置DDL日志下载功能开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON，开启。
    - OFF，关闭。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB SetDdlLogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetDdlLogPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "keep_days": 1,
    "switch_status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SetDdlLogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflow_id
    string    **参数解释**：
    
    任务流ID。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workflow_id": "e0da068a-0116-4df8-a374-736c3a4ffd83"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
