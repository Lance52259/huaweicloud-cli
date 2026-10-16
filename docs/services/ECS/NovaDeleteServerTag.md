# NovaDeleteServerTag

删除弹性云服务器指定标签。

需在客户端通过以下HTTP header指定微版本号：X-OpenStack-Nova-API-Version: 2.26。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`DELETE /v2.1/{{project_id}}/servers/{{server_id}}/tags/{{tag}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_id
    required    string    path    云服务器ID。
  --tag
    required    string    path    待删除标签的key。如果未指定具体的标签key，将删除该弹性云服务器的所有标签。
    
    > 说明:
    
    - 系统近期对标签功能进行了升级。如果之前添加的Tag为“Key.Value”的形式，则删除的时候需要使用“Key”来删除。
    
    - 例如：之前添加的tag为“a.b”,则系统升级后，删除时使用“a”。
```

## 请求示例

```bash
hcloud ECS NovaDeleteServerTag --cli-profile=profileName --project_id=value --server_id=value --tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
