# ShowSupportKeyString

支持的关键字

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auto-sql-limiting/support-key-string`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    query    数据库引擎类型
```

## 请求示例

```bash
hcloud DAS ShowSupportKeyString --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  support_key_str
    boolean    实例是否使用关键字自治限流功能。true：可用，false：不可用
  instance_type
    string    实例类型
  instance_detail_version
    string    实例详细版本号
  error_msg
    string    当support_key_str为False时展示errorMsg
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
