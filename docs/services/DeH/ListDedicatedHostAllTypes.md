# ListDedicatedHostAllTypes

查询专属主机类型列表。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/dedicated-host-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    -
  --flavor
    optional    string    query    -
  --host_type
    optional    string    query    -
  --limit
    optional    string    query    -
  --marker
    optional    string    query    -
```

## 请求示例

1. 执行 `hcloud DeH ListDedicatedHostAllTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DeH ListDedicatedHostAllTypes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "flavor": "value",
    "host_type": "value",
    "limit": "value",
    "marker": "value"
  }
}
```

```bash
hcloud DeH ListDedicatedHostAllTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dedicated_host_types.[N].host_type
    string    专属主机类型。
  dedicated_host_types.[N].vcpus
    integer    专属主机类型的vCPU数量。
  dedicated_host_types.[N].cores
    integer    专属主机类型的核心数量。
  dedicated_host_types.[N].sockets
    integer    专属主机类型的物理套接字数量。
  dedicated_host_types.[N].memory
    integer    专属主机类型的内存大小。
  dedicated_host_types.[N].supported_flavors.[N]
    array<string>    专属主机规格列表。
  dedicated_host_types.[N].category
    string    专属主机类型的类别。
  dedicated_host_types.[N].availability_zone_offerings.[N].availability_zone
    string    -
  dedicated_host_types.[N].availability_zone_offerings.[N].status
    string    -
  page_info.next_marker
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
