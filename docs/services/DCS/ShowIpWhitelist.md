# ShowIpWhitelist

查询指定实例的IP白名单。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instance/{{instance_id}}/whitelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowIpWhitelist --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  enable_whitelist
    boolean    是否启用白名单（true/false）。
  whitelist.[N].group_name
    string    白名单分组名称，每个实例支持创建4个分组。
  whitelist.[N].ip_list.[N]
    array<string>    白名单分组下的IP列表,每个实例最多可以添加20个IP地址/地址段。如果有多个，可以用逗号分隔。不支持的IP和地址段：0.0.0.0和0.0.0.0/0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_whitelist": true,
  "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
  "whitelist": {
    "group_name": "test001",
    "ip_list": [
      "10.10.10.1",
      "10.10.10.2"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
