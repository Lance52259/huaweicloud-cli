# UpdateAutopilotChart

更新模板

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /autopilot/v2/charts/{{chart_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --chart_id
    required    string    path    **参数解释：**
    模板的ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --content
    required    file    formData    **参数解释：**
    模板包文件。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --parameters
    optional    string    formData    **参数解释：**
    更新模板的配置参数，示例如下："{\"override\":true,\"skip_lint\":true,\"source\":\"package\"}"。
    **约束限制：**
    不涉及
    **取值范围：**
    - skip_lint：是否验证上传的模板
    - override：是否覆盖已存在的模板
    - visible：模板是否可见
    
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpdateAutopilotChart/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdateAutopilotChart/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "content": "path/to/file",
    "parameters": "value"
  },
  "path": {
    "chart_id": "value"
  }
}
```

```bash
hcloud CCE UpdateAutopilotChart/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    模板ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    模板名称
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  values
    string    **参数解释：**
    模板值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  translate
    string    **参数解释：**
    模板翻译资源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  instruction
    string    **参数解释：**
    模板介绍
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  version
    string    **参数解释：**
    模板版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  description
    string    **参数解释：**
    模板描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  source
    string    **参数解释：**
    模板的来源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  icon_url
    string    **参数解释：**
    模板的图标链接
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  public
    boolean    **参数解释：**
    是否公开模板
    **约束限制：**
    不涉及
    **取值范围：**
    - true：公开模板
    - false：不公开模板
    
    **默认取值：**
    false
  chart_url
    string    **参数解释：**
    模板的链接
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  create_at
    string    **参数解释：**
    创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  update_at
    string    **参数解释：**
    更新时间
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
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
