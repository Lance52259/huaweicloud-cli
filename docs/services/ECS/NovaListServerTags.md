# NovaListServerTags

查看弹性云服务器的所有Tag。

需在客户端通过以下HTTP header指定微版本号：X-OpenStack-Nova-API-Version: 2.26。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/{{server_id}}/tags`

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
```

## 请求示例

```bash
hcloud ECS NovaListServerTags --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N]
    array<string>    云服务器tag列表。
    
    系统近期对标签功能进行了升级，升级后，返回的tag值遵循如下规则：
    
    - key与value使用“=”连接，如“key=value”。
    
    - 如果value为空字符串，则仅返回key。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    "baz",
    "foo",
    "qux"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
