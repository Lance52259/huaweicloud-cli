# UpdateProjectGeneralPolicy

更新项目的基本设置信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{project_id}}/general-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --branch_name_regex
    optional    string    body    **参数解释：**
    分支名称正则表达式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --disable_fork
    optional    boolean    body    **参数解释：**
    是否禁用fork。
  --generate_pre_merge_ref
    optional    boolean    body    **参数解释：**
    生成合并请求预合并。
  --tag_name_regex
    optional    string    body    **参数解释：**
    标签名正则表达式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch_name_regex": "string",
    "disable_fork": true,
    "generate_pre_merge_ref": true,
    "tag_name_regex": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disable_fork
    boolean    **参数解释：**
    是否禁用fork。
  branch_name_regex
    string    **参数解释：**
    分支名称正则表达式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  tag_name_regex
    string    **参数解释：**
    标签名正则表达式。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  generate_pre_merge_ref
    boolean    **参数解释：**
    生成合并请求预合并。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch_name_regex": null,
  "disable_fork": false,
  "generate_pre_merge_ref": false,
  "tag_name_regex": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
