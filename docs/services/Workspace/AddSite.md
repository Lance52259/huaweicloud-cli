# AddSite

新增站点信息的接口。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sites`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --site_configs.[N].access_config.access_mode
    required    string    body    接入方式。
    - INTERNET：表示Internet接入。
    - DEDICATED：表示专线接入。
    - BOTH：表示两种接入方式都支持。
  --site_configs.[N].access_config.dedicated_cidrs
    optional    string    body    专线接入网段列表，多个网段信息用分号隔开，列表长度不超过5。
  --site_configs.[N].availability_zone
    optional    string    body    开通服务资源使用的可用分区。
  --site_configs.[N].network_config.subnet_ids.[N]
    optional    array<string>    body    指定业务子网的网络id。
  --site_configs.[N].network_config.vpc_id
    optional    string    body    VPC ID。
```

## 请求示例

1. 执行 `hcloud Workspace AddSite --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace AddSite --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "site_configs": [
      {
        "access_config": {
          "access_mode": "value",
          "dedicated_cidrs": "value"
        },
        "availability_zone": "value",
        "network_config": {
          "subnet_ids": [
            {}
          ],
          "vpc_id": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace AddSite --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    初始化站点的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "040504q59-3527-4bw4-955b-c586fw22e11q633"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
