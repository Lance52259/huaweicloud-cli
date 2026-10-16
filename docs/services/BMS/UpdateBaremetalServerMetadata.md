# UpdateBaremetalServerMetadata

更新裸金属服务器元数据。如果元数据中没有待更新字段，则自动添加该字段。如果元数据中已存在待更新字段，则直接更新字段值；如果元数据中的字段不再请求参数中，则保持不变

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/baremetalservers/{{server_id}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID
  --metadata.{*}
    required    string    body    用户自定义metadata键值对。
    
    结构体允许为空，取值为空时不更新数据。
```

## 请求示例

```bash
hcloud BMS UpdateBaremetalServerMetadata --cli-profile=profileName --project_id=value --server_id=value --metadata.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.{*}
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "key": "value"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
