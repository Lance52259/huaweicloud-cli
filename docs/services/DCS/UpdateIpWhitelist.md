# UpdateIpWhitelist

为指定实例设置IP白名单分组，包含创建、停用、编辑、删除白名单四个功能

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instance/{{instance_id}}/whitelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --enable_whitelist
    required    boolean    body    是否启用白名单（true/false）。
  --whitelist.[N].group_name
    required    string    body    白名单分组名称，每个实例支持创建4个分组。
  --whitelist.[N].ip_list.[N]
    required    array<string>    body    白名单分组下的IP列表,每个实例最多可以添加20个IP地址/地址段。如果有多个，可以用逗号分隔。不支持的IP和地址段：0.0.0.0和0.0.0.0/0
  --instance_id
    optional    string    body    实例ID
```

## 请求示例

1. 执行 `hcloud DCS UpdateIpWhitelist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateIpWhitelist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable_whitelist": true,
    "instance_id": "value",
    "whitelist": [
      {
        "group_name": "value",
        "ip_list": [
          {}
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateIpWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
