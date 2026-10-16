# UpdateImageServer

修改镜像实例。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/image-servers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    镜像实例唯一标识。
  --description
    optional    string    body    服务器组描述。
  --name
    optional    string    body    镜像实例名称，名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成，不能有空格。
    2. 长度范围1~64个字符。
```

## 请求示例

```bash
hcloud WorkspaceApp UpdateImageServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
