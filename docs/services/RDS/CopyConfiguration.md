# CopyConfiguration

复制参数模板

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/{{config_id}}/copy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数模板ID
  --name
    required    string    body    只支持a-zA-Z0-9._- 以上字符，长度限制1-64字符
  --description
    optional    string    body    不支持 !<>=&" ' 字符，长度限制0-256字符
```

## 请求示例

```bash
hcloud RDS CopyConfiguration --cli-profile=profileName --project_id=value --config_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-10-31T08:24:06+0000",
  "datastore_name": "sqlserver",
  "datastore_version_name": "2017_EE",
  "description": "复制V3",
  "id": "a73a272e50ba427397e90992fbb96f3cpr04",
  "name": "copy_by_v31",
  "update_time": "2022-10-31T08:24:06+0000"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
