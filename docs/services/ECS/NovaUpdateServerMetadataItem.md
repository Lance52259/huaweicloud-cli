# NovaUpdateServerMetadataItem

设置云服务器指定key的元数据。

- 如果元数据中没有待更新字段，则自动添加该字段。
- 如果元数据中已存在待更新字段，则直接更新字段值

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/{{project_id}}/servers/{{server_id}}/metadata/{{key}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    待修改的云服务器metadata键值。
  --server_id
    required    string    path    云服务器ID。
  --meta.{*}
    required    string    body    用户自定义metadata键值对。
    
    最大长度255个Unicode字符，键不能为空。键可以为大写字母（A-Z）、小写字母（a-z）、数字（0-9）、中划线（-）、下划线（_）、冒号（:）和小数点（.）。
```

## 请求示例

```bash
hcloud ECS NovaUpdateServerMetadataItem --cli-profile=profileName --project_id=value --key=value --server_id=value --meta.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta.{*}
    string    用户自定义metadata键值对。
    
    最大长度255个Unicode字符，键不能为空。键可以为大写字母（A-Z）、小写字母（a-z）、数字（0-9）、中划线（-）、下划线（_）、冒号（:）和小数点（.）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta": {
    "key": "value"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
