# UpdateAccessMode

用于修改站点接入方式。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/sites/{{site_id}}/access-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --site_id
    required    string    path    站点ID。
  --access_mode
    optional    string    body    接入模式。
    - INTERNET：互联网接入。
    - DEDICATED：专线接入。
    - BOTH：代表两种接入方式都支持。
  --apply_shared_vpc_dedicated_param.address
    optional    string    body    租户指定的共享Vpc专线地址。
  --apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    开通服务资源使用的可用分区，默认随机使用2个可用区。
  --apply_shared_vpc_dedicated_param.port
    optional    integer    body    租户指定共享Vpc专线地址端口。
  --dedicated_cidrs
    optional    string    body    专线接入网段列表，多个网段信息用分号隔开，列表长度不超过5。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateAccessMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAccessMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_mode": "value",
    "apply_shared_vpc_dedicated_param": {
      "address": "value",
      "availability_zone": [
        {}
      ],
      "port": 1
    },
    "dedicated_cidrs": "value"
  },
  "path": {
    "project_id": "value",
    "site_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAccessMode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "040504728-3697-4b7f-9af2b-c586fa2eq5c1633"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
