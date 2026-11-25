# UpdateGaussMySqlConfiguration

修改指定参数模板的参数信息，包括名称、描述、指定参数的值。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{configuration_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --configuration_id
    required    string    path    参数模板ID。
  --description
    optional    string    body    参数模板描述。默认为空。取值范围：长度不超过256个字符，且不能包含回车和特殊字符 ! < " = ' > &
  --name
    optional    string    body    参数模板名称。
    
    取值范围：长度1到64个字符之间，区分大小写字母，可包含字母、数字、中划线、下划线或句点，不能包含其他特殊字符。参数模板描述，参数名和参数值映射关系三项不能同时为空。
  --parameter_values.{*}
    optional    string    body    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义的参数值。不传入该参数，则保持原参数信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB UpdateGaussMySqlConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateGaussMySqlConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "parameter_values": {
      "{*}": {
        "max_connections": "10"
      }
    }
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
hcloud GaussDB UpdateGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "f6cb21fe-186a-4931-b20d-764ced1f1f6b"
}
```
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
