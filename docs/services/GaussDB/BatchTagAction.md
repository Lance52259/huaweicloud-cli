# BatchTagAction

批量添加或删除指定实例的标签。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --action
    required    string    body    操作标识，取值：
    - create，表示添加标签。
    - delete，表示删除标签。
  --tags.[N].key
    required    string    body    标签键。最大长度36个unicode字符，不能为null或者空字符串，不能为空格。
    
    字符集：0-9，A-Z，a-z，“_”，“-”，中文。
  --tags.[N].value
    optional    string    body    标签值。最大长度43个unicode字符，可以为空字符串，不能为空格。
    
    字符集：0-9，A-Z，a-z，“_”，“.”，“-”，中文。
    - “action”值为“create”时，该参数必选。
    - “action”值为“delete”时，如果value有值，按照key-value删除，如果value没值，则按照key删除。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB BatchTagAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB BatchTagAction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB BatchTagAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
