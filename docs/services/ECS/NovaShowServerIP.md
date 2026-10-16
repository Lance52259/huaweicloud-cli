# NovaShowServerIP

查询指定弹性云服务器的指定网络。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/{{server_id}}/ips/{{networkName}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --networkName
    required    string    path    云服务器网络名称。
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS NovaShowServerIP --cli-profile=profileName --project_id=value --networkName=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}.[N].addr
    string    IP地址。
  {*}.[N].version
    integer    IP地址类型，值为4或6。
    
    4：IP地址类型是IPv4
    6：IP地址类型是IPv6
  {*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    扩展属性，MAC地址。
  {*}.[N].OS-EXT-IPS:type
    string    扩展属性，分配IP地址方式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "demo_net": [
    {
      "addr": "10.0.0.4",
      "version": 4
    },
    {
      "addr": "192.150.73.132",
      "version": 4
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
