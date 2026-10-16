# ListComponentTemplates

查询在配置流程时的插件配置模板列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --search_value
    optional    string    query    插件配置模板名称
```

## 请求示例

1. 执行 `hcloud SecMaster ListComponentTemplates/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListComponentTemplates/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search_value": "value"
  }
}
```

```bash
hcloud SecMaster ListComponentTemplates/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    响应的返回码
    **约束限制**:
    不涉及
  total
    integer    **参数解释**:
    数据总条数
    **约束限制**:
    不涉及
  size
    integer    **参数解释**:
    当前页大小
    **约束限制**:
    不涉及
  page
    integer    **参数解释**:
    当前页码
    **约束限制**:
    不涉及
  message
    string    **参数解释**:
    响应的错误信息
    **约束限制**:
    不涉及
  success
    boolean    **参数解释**:
    是否响应成功
    **约束限制**:
    不涉及
  request_id
    string    **参数解释**:
    请求id
    **约束限制**:
    不涉及
  data.[N].id
    string    模板id
  data.[N].component_id
    string    插件id
  data.[N].template_name
    string    插件配置模板名称
  data.[N].task_config
    string    插件action的配置内容
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    更新时间
  data.[N].project_id
    string    项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
      "create_time": "2025-08-26T18:53:27.566Z+0800",
      "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "task_config": "{\"action\":\"queryEs\",\"input\":{}}",
      "template_name": "demo_template",
      "update_time": "2025-08-26T18:53:27.566Z+0800"
    }
  ],
  "message": "message",
  "page": 1,
  "request_id": "xxxxxx",
  "size": 1,
  "success": true,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
