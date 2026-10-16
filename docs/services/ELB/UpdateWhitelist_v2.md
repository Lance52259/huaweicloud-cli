# UpdateWhitelist

更新白名单。可以打开或关闭白名单，或更新访问控制的IP。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/elb/whitelists/{{whitelist_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --whitelist_id
    required    string    path    待更新的白名单id
  --whitelist.enable_whitelist
    optional    boolean    body    是否开启白名单访问控制开关。true：开启；false：关闭
  --whitelist.whitelist
    optional    string    body    白名单IP列表。可以是ip，例如192.168.10.123；也可以是一个网段，例如192.168.10.1/24；不同的值之间用逗号分隔
```

## 请求示例

```bash
hcloud ELB UpdateWhitelist/v2 --cli-profile=profileName --project_id=value --whitelist_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  whitelist.id
    string    白名单id
  whitelist.tenant_id
    string    白名单所在的项目ID
  whitelist.listener_id
    string    白名单关联的监听器ID
  whitelist.enable_whitelist
    boolean    是否开启白名单访问控制开关。true：开启；false：关闭
  whitelist.whitelist
    string    白名单IP列表。可以是ip，例如192.168.10.123；也可以是一个网段，例如192.168.10.1/24；不同的值之间用逗号分隔
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "whitelist": {
    "enable_whitelist": true,
    "id": "eabfefa3fd1740a88a47ad98e132d238",
    "listener_id": "eabfefa3fd1740a88a47ad98e132d238",
    "tenant_id": "eabfefa3fd1740a88a47ad98e132d238",
    "whitelist": "192.168.11.1,192.168.0.1/24,192.168.201.18/8,100.164.0.1/24"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
