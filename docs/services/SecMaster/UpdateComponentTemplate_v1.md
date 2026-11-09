# UpdateComponentTemplate

更新某个在配置流程时的插件配置模板

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/template/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    插件配置模板ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --component_id
    required    string    body    插件ID
  --task_config
    required    string    body    插件action的配置内容
  --template_name
    required    string    body    插件模板的名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateComponentTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateComponentTemplate/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
    "task_config": "{\"action\":\"queryEs\",\"input\":{}}",
    "template_name": "插件模板测试"
  },
  "path": {
    "project_id": "value",
    "template_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateComponentTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  success
    boolean    请求状态
  request_id
    string    请求id
  data.id
    string    模板id
  data.component_id
    string    插件id
  data.template_name
    string    插件配置模板名称
  data.task_config
    string    插件action的配置内容
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
  data.project_id
    string    项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
    "create_time": "2025-08-26T18:53:27.566Z+0800",
    "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "task_config": "{\"action\":\"queryEs\",\"input\":{}}",
    "template_name": "demo_template",
    "update_time": "2025-08-26T18:53:27.566Z+0800"
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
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
