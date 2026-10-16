# ListAutopilotCharts

获取模板列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v2/charts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCE ListAutopilotCharts/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    模板ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].name
    string    **参数解释：**
    模板名称
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].values
    string    **参数解释：**
    模板值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].translate
    string    **参数解释：**
    模板翻译资源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].instruction
    string    **参数解释：**
    模板介绍
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].version
    string    **参数解释：**
    模板版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].description
    string    **参数解释：**
    模板描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].source
    string    **参数解释：**
    模板的来源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].icon_url
    string    **参数解释：**
    模板的图标链接
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].public
    boolean    **参数解释：**
    是否公开模板
    **约束限制：**
    不涉及
    **取值范围：**
    - true：公开模板
    - false：不公开模板
    
    **默认取值：**
    false
  [N].chart_url
    string    **参数解释：**
    模板的链接
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].create_at
    string    **参数解释：**
    创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].update_at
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
[
  {
    "chart_url": "magento-mysql-1.0.0.tgz",
    "create_at": "2021-08-20T08:00:29Z",
    "description": "chart description",
    "icon_url": "https://example.com/magento-stack-110x117.png",
    "id": "1abd3bd6-0258-11ec-b8b0-0255ac100b05",
    "instruction": "",
    "name": "magento-mysql",
    "public": false,
    "source": "",
    "translate": "",
    "update_at": "2021-08-20T08:00:29Z",
    "values": "",
    "version": "1.0.0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
