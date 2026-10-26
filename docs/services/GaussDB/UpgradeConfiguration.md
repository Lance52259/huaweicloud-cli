# UpgradeConfiguration

更新自定义参数模板，将模板参数值同步为系统默认模板的值，包含规格参数值。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{configuration_id}}/upgrade`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB UpgradeConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpgradeConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB UpgradeConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
