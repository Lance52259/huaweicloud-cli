# SwitchGaussMySqlConfiguration

指定实例变更参数模板。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{configuration_id}}/apply`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --configuration_id
    required    string    path    参数模板ID。
  --instance_ids.[N]
    required    array<string>    body    实例ID列表。列表长度限制在10以内。
  --is_update_param_group_version
    optional    boolean    body    **参数解释**：
    
    是否更新实例参数组版本，更新后实例规格变更时默认的规格参数值会以最新版本的为准。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：是。
    - false：否。
    
    **默认取值**：
    
      false。
```

## 请求示例

1. 执行 `hcloud GaussDB SwitchGaussMySqlConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SwitchGaussMySqlConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "is_update_param_group_version": true
  },
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SwitchGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    
    应用参数模板的任务ID。
    
    **取值范围**：
    
    不涉及。
  param_group_name
    string    **参数解释**：
    
    参数模板的名称。
    
    **取值范围**：
    
    支持Default-TaurusDB V2.0和用户自定义参数模板，其中Default-TaurusDB V2.0表示TaurusDB系统默认参数模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "bf26cf3c-d046-4080-bb45-f114be7afa5f",
  "param_group_name": "taurus_template"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
