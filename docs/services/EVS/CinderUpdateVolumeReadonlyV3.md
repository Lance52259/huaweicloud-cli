# CinderUpdateVolumeReadonlyV3

设置云硬盘只读标识。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/volumes/{{volume_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID。
  --os-update_readonly_flag.readonly
    required    boolean    body    是否只读标识。
    true：表示只读。
    false：表示非只读。
```

## 请求示例

```bash
hcloud EVS CinderUpdateVolumeReadonlyV3 --cli-profile=profileName --project_id=value --volume_id=value --os-update_readonly_flag.readonly=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  
    string    没有响应内容
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
