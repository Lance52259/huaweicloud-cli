# UpgradeConfiguration

更新自定义参数模板，将模板参数值同步为系统默认模板的值，包含规格参数值。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{configuration_id}}/upgrade`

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
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --configuration_id
    required    string    path    **参数解释**：
    
    参数模板ID，此参数是参数模板的唯一标识。
    获取方法请参见[查询参数模板](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlConfigurations.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --parameters.[N]
    optional    array<string>    body    **参数解释**：
    
    需要更新的差异参数名称列表。
    - 若参数有值传入：将该参数更新为系统默认模板的值。
    - 若参数传入空值或未传入：保留自定义模板中的原有值。
    
    **约束限制**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB UpgradeConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpgradeConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "parameters": [
      {}
    ]
  },
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpgradeConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：
    
    参数模板名称。
    
    **取值范围**：
    
    不涉及。
  diff_parameters.[N].name
    string    **参数解释**：
    
    参数名称。
    
    **取值范围**：
    
    不涉及。
  diff_parameters.[N].source_value
    string    **参数解释**：
    
    源参数值（当前模板中的值）。
    
    **取值范围**：
    
    不涉及。
  diff_parameters.[N].target_value
    string    **参数解释**：
    
    目标参数值（系统默认模板中的值）。
    
    **取值范围**：
    
    不涉及。
  skipped_parameter_names.[N]
    array<string>    **参数解释**：
    
    执行更新操作被跳过的参数名称列表（原值与目标值相同）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "diff_parameters": [
    {
      "name": "max_connections",
      "source_value": "100",
      "target_value": "200"
    }
  ],
  "name": "paramTemplate-test",
  "skipped_parameter_names": [
    "innodb_buffer_pool_size"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
