# ShowJobResource

该API用于查看某个project某个分组下的具体资源信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/resources/{{resource_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_name
    required    string    path    资源名。
  --group
    optional    string    query    -
```

## 请求示例

```bash
hcloud DLI ShowJobResource --cli-profile=profileName --project_id=value --resource_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    资源包上传的unix时间。是单位为“毫秒”的时间戳。
  owner
    string    资源包拥有者
  resource_name
    string    资源名。
  resource_type
    string    资源类型。
  status
    string    "UPLOADING"表示正在上传
    "READY"表示资源包已上传
    "FAILED"表示资源包上传失败
  underlying_name
    string    资源包在队列中的名字。
  update_time
    integer    更新已上传资源包的unix时间。是单位为“毫秒”的时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "owner": "string",
  "resource_name": "luxor-router-1.1.1.jar",
  "resource_type": "jar",
  "status": "READY",
  "underlying_name": "3efffb4f-40e9-455e-8b5a-a23b4d355e46_luxor-router-1.1.1.jar",
  "update_time": 0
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
