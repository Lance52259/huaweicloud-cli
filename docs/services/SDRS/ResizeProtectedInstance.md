# ResizeProtectedInstance

变更指定保护实例中弹性云服务器的规格，包括：同时变更生产站点云服务器和容灾站点云服务器的规格。
仅变更生产站点云服务器的规格，容灾站点云服务器规格不变。
生产站点云服务器规格不变，仅变更容灾站点云服务器的规格。
当且仅当待变更规格的云服务器处于关机状态时，才能执行此操作。
 说明：不同规格的云服务器在性能上存在差异，可能会对云服务器上运行的应用产生影响。
为保证切换/故障切换后云服务器的性能，建议容灾站点服务器的规格（CPU、内存）不低于生产站点云服务器的规格（CPU、内存）。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances/{{protected_instance_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instance_id
    required    string    path    保护实例的ID。
  --resize.dr_dedicated_host_id
    optional    string    body    新容灾站点专属主机ID。 说明：容灾站点云服务器在专属主机上时，变更规格需要指定此参数。可以指定为容灾站点云服务器当前所在专属主机ID或其他专属主机ID。
  --resize.dr_flavorRef
    optional    string    body    变更规格后，容灾站点云服务器的flavor ID。可通过查询云服务器规格变更支持列表接口获取。 说明：系统支持仅变更容灾站点云服务器的规格。此时，请使用dr_flavorRef参数。当flavorRef参数有值时，dr_flavorRef参数不生效。
  --resize.flavorRef
    optional    string    body    变更规格后，生产站点云服务器和容灾站点云服务器的flavor ID。可通过查询云服务器规格变更支持列表接口获取。 说明：系统支持同时变更生产站点云服务器和容灾站点云服务器的规格。如需同时变更，请使用flavorRef参数，变更规格后，生产站点云服务器和容灾站点云服务器的规格相同。
  --resize.production_dedicated_host_id
    optional    string    body    新生产站点专属主机ID。 说明：生产站点云服务器在专属主机上时，变更规格需要指定此参数。可以指定为生产站点云服务器当前所在专属主机ID或其他专属主机ID。
  --resize.production_flavorRef
    optional    string    body    变更规格后，生产站点云服务器的flavor ID。可通过查询云服务器规格变更支持列表接口获取。 说明：系统支持仅变更生产站点云服务器的规格。此时，请使用production_flavorRef参数。当flavorRef参数有值时，production_flavorRef参数不生效。
```

## 请求示例

1. 执行 `hcloud SDRS ResizeProtectedInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ResizeProtectedInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resize": {
      "dr_dedicated_host_id": "value",
      "dr_flavorRef": "value",
      "flavorRef": "value",
      "production_dedicated_host_id": "value",
      "production_flavorRef": "value"
    }
  },
  "path": {
    "project_id": "value",
    "protected_instance_id": "value"
  }
}
```

```bash
hcloud SDRS ResizeProtectedInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000011db92d70162db9d20df32ch"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
