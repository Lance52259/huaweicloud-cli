# UpdateSubnetIds

用于修改站点业务子网。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/sites/{{site_id}}/subnet-ids`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --site_id
    required    string    path    站点ID。
  --subnet_ids.[N]
    optional    array<string>    body    业务子网id。
  --vpc_config_infos.[N].default_access_vpc
    optional    boolean    body    是否为默认接入VPC。
  --vpc_config_infos.[N].subnet_ids.[N]
    optional    array<string>    body    子网ID列表。
  --vpc_config_infos.[N].used_subnet_ids.[N]
    optional    array<string>    body    已使用的子网信息。
  --vpc_config_infos.[N].vpc_id
    optional    string    body    VPC ID。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateSubnetIds --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateSubnetIds --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subnet_ids": [
      {}
    ],
    "vpc_config_infos": [
      {
        "default_access_vpc": true,
        "subnet_ids": [
          {}
        ],
        "used_subnet_ids": [
          {}
        ],
        "vpc_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "site_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateSubnetIds --cli-profile=profileName --cli-jsonInput=request.json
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
