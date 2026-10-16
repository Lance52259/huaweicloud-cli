# UpdateIpdLabel

更新标签，支持更新标题和颜色。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/ipdprojectservice/projects/{{project_id}}/tags/{{label_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --label_id
    required    string    path    标签ID，标签唯一标识。 可以通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  --category_types.[N]
    required    array<string>    body    标签所属工作项类型编码。
  --color
    required    string    body    标签颜色，作为更新参数时非必填。
  --title
    required    string    body    标签标题。 1~30个字符。
  --label_type
    optional    string    body    标签所属工作项类型，对应工作项的type字段，枚举类型。不推荐使用此参数，建议使用category_types参数。
```

## 请求示例

1. 执行 `hcloud ProjectMan UpdateIpdLabel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateIpdLabel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category_types": [
      {}
    ],
    "color": "value",
    "label_type": "value",
    "title": "value"
  },
  "path": {
    "label_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UpdateIpdLabel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    返回状态。
  message
    string    响应信息
  result.category_types.[N]
    array<string>    标签所属工作项类型编码。
  result.color
    string    标签颜色RGB。 0~16个字符。
  result.title
    string    标签标题。 2~256个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "ok",
  "result": {
    "category_types": [
      "IR"
    ],
    "color": "#A6DD82",
    "title": "Tag-RR-01"
  },
  "status": "success"
}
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
