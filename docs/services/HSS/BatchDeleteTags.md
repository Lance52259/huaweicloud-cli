# BatchDeleteTags

批量删除标签。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`DELETE /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**:
    资源ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --resource_type
    required    string    path    **参数解释**:
    由标签管理服务定义的资源类别，企业主机安全服务调用此接口时资源类别为hss
    **约束限制**:
    不涉及
    **取值范围**:
    - hss：hss
    
    **默认取值**:
    不涉及
  --tags.[N].key
    required    string    body    **参数解释**:
    键。
    **约束限制**:
    key不能为空。
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  --tags.[N].value
    required    string    body    **参数解释**:
    值。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  --sys_tags.[N].key
    optional    string    body    **参数解释**:
    键。
    **约束限制**:
    key不能为空。
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  --sys_tags.[N].value
    optional    string    body    **参数解释**:
    值。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchDeleteTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
