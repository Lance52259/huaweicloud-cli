# ListIpdLabels

查询标签列表，不分页，支持按标题搜索。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category_types
    optional    string    query    工作项类型编码。
  --label_type
    optional    string    query    标签归属的工作项分类，不传该参数时默认查询所有类型下的标签。不推荐使用此参数，建议使用category_types参数。
  --title
    optional    string    query    标签名称
```

## 请求示例

```bash
hcloud ProjectMan ListIpdLabels --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.data.[N].id
    string    标签ID，可通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  result.data.[N].category_types.[N]
    array<string>    标签所属工作项类型编码。
  result.data.[N].label_type
    string    标签所属工作项类型，对应工作项的type字段，枚举类型。
  result.data.[N].color
    string    标签颜色RGB。 0~16个字符。
  result.data.[N].title
    string    标签标题。 1~30个字符。
  result.total
    integer    标签总数
  status
    string    返回状态。
  message
    string    请求失败时的错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"status\": \"success\",\n  \"result\": {\n    \"data\": [\n      {\n        \"id\": \"1030082514003210240\",\n        \"label_type\": \"bug\"\n        \"category_types\": \"Bug\",\n        \"color\": \"#A97AF8\",\n        \"title\": \"Bug11\"\n      }\n    ],\n    \"total\": 7\n  }\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
