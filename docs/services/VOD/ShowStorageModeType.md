# ShowStorageModeType

查询媒资降冷配置。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/storage-mode-type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud VOD ShowStorageModeType --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_mode_type
    string    降冷模式。
    取值如下：
    - WHOLE：整个媒资粒度。
    - ORIGIN：原文件粒度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "storage_mode_type": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
