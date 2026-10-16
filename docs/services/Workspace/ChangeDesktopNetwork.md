# ChangeDesktopNetwork

切换桌面vpc、子网、ip、安全组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/desktops/{{desktop_id}}/networks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
  --security_group_ids.[N]
    required    array<string>    body    安全组ID列表。
  --private_ip
    optional    string    body    指定私有IP地址。
  --subnet_id
    optional    string    body    待切换子网的ID。选填。如果要修改网络，该字段必传
  --vpc_id
    optional    string    body    待切换VPC的ID。选填。如果要修改网络，该字段必传
```

## 请求示例

1. 执行 `hcloud Workspace ChangeDesktopNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ChangeDesktopNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "private_ip": "value",
    "security_group_ids": [
      {}
    ],
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ChangeDesktopNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
