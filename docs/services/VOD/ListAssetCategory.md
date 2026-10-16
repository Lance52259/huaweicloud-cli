# ListAssetCategory

查询指定分类信息，及其子分类（即下一级分类）的列表。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/category`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --id
    required    integer    query    视频分类ID。
    
    若设置为0，则查询所有一级分类。
```

## 请求示例

```bash
hcloud VOD ListAssetCategory --cli-profile=profileName --project_id=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    分类ID。
  [N].name
    string    分类名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "children": [
      {
        "children": [],
        "id": "335",
        "name": "电视"
      }
    ],
    "id": "334",
    "name": "电影"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
