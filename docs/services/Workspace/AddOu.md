# AddOu

该接口用于创建OU。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/ous`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    required    string    body    域名称。
  --ou_name
    required    string    body    OU名称。
  --description
    optional    string    body    描述。
```

## 请求示例

```bash
hcloud Workspace AddOu --cli-profile=profileName --project_id=value --domain=value --ou_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    创建OU的id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "2c90833f7f435594017f446a684b0017"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
