# NovaCreateFloatingIp

创建浮动IP。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-floating-ips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool
    optional    string    body    用于分配浮动IP的资源池的名字，如果不指定，则使用默认资源池。
```

## 请求示例

```bash
hcloud ECS NovaCreateFloatingIp --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  floating_ip.fixed_ip
    string    私有IP地址.
  floating_ip.id
    string    浮动IP的ID，UUID格式。
  floating_ip.instance_id
    string    被绑定主机的ID，UUID格式。
  floating_ip.ip
    string    浮动IP的ip地址。
  floating_ip.pool
    string    网络资源池名称，用于分配浮动IP。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "floating_ip": {
    "fixed_ip": null,
    "id": "7aa2aa63-3097-4cfe-a2e4-596c301d3b1b",
    "instance_id": null,
    "ip": "10.154.53.184",
    "pool": "external"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
