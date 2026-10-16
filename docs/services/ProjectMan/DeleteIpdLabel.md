# DeleteIpdLabel

删除标签

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`DELETE /v1/ipdprojectservice/projects/{{project_id}}/tags/{{label_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --label_id
    required    string    path    标签Id
```

## 请求示例

```bash
hcloud ProjectMan DeleteIpdLabel --cli-profile=profileName --project_id=value --label_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求状态
  message
    string    请求失败原因
  result.id
    string    标签ID，可通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  result.category_types.[N]
    array<string>    标签所属工作项类型编码。
  result.label_type
    string    标签所属工作项类型，对应工作项的type字段，枚举类型。
  result.color
    string    标签颜色RGB。 0~16个字符。
  result.title
    string    标签标题。 1~30个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "ok",
  "result": {
    "id": "1030868827803529217"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
