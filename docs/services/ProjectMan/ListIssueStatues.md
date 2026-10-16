# ListIssueStatues

根据工作项查询工作项下的状态信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/category/{{category_id}}/statuses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category_id
    required    string    path    工作项类型5位id
```

## 请求示例

```bash
hcloud ProjectMan ListIssueStatues --cli-profile=profileName --project_id=value --category_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数
  result.[N].code
    string    状态编码
  result.[N].name
    string    状态名称
  result.[N].belonging
    string    工作项的状态属性
  status
    string    状态码
  message
    string    响应信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"status\": \"success\",\n  \"message\": null,\n  \"result\": [\n    {\n      \"code\": \"Start\",\n      \"name\": \"初始\",\n      \"belonging\": \"START\"\n    }\n  ],\n  \"total\": 1\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
