# CreateWhitelist

创建白名单，控制监听器的访问权限。若开启了白名单功能，只有白名单中放通的IP可以访问该监听器的后端服务。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/whitelists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --whitelist.listener_id
    required    string    body    白名单关联的监听器ID
  --whitelist.enable_whitelist
    optional    boolean    body    是否开启白名单访问控制开关。true：开启；false：关闭
  --whitelist.tenant_id
    optional    string    body    白名单所在的项目ID
  --whitelist.whitelist
    optional    string    body    白名单IP列表。可以是ip，例如192.168.10.123。也可以是一个网段，例如192.168.10.1/24。不同的值之间用逗号分隔。
    不传，默认为空。
```

## 请求示例

1. 执行 `hcloud ELB CreateWhitelist/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateWhitelist/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "whitelist": {
      "enable_whitelist": true,
      "listener_id": "value",
      "tenant_id": "value",
      "whitelist": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateWhitelist/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
