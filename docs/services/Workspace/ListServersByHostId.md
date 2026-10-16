# ListServersByHostId

查询云办公主机包含桌面信息，提供给console使用。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/hosts/{{host_id}}/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    云办公主机id。
  --limit
    optional    integer    query    每页显示的数量。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - vcpu CPU核数
    - memory 内存大小
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
```

## 请求示例

1. 执行 `hcloud Workspace ListServersByHostId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListServersByHostId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

```bash
hcloud Workspace ListServersByHostId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].type
    string    类型，render-desktop表示渲染桌面，wdh-desktop表示专属主机桌面。
  servers.[N].created
    string    创建时间。
  servers.[N].desktop_id
    string    桌面id。
  servers.[N].desktop_product_id
    string    桌面套餐ID。
  servers.[N].computer_name
    string    机器名称。
  servers.[N].status
    string    机器状态。
  servers.[N].tenant_id
    string    租户id。
  servers.[N].updated
    string    更新时间。
  servers.[N].task_state
    string    任务状态。
  servers.[N].image_id
    string    镜像id。
  servers.[N].image_name
    string    镜像名称。
  servers.[N].vcpu
    integer    CPU核数。
  servers.[N].memory
    integer    内存大小, 单位MB。
  servers.[N].ip_addresses.[N]
    array<string>    ip地址。
  servers.[N].availability_zone
    string    区域。
  servers.[N].process
    integer    桌面任务进度， 取值范围0-100以及null，null表示该桌面无任务，0-100表明该任务进度的百分比。
  total
    integer    计算机实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "availability_zone": "cn-north-7c",
      "computer_name": "new-server-test",
      "created": "2012-09-07T16:56:37Z",
      "desktop_id": "05184ba3-00ba-4fbc-b7a2-03b62b884931",
      "image_id": "1ce5800a-e487-4c1b-b264-3353a39e2b4b",
      "ip_addresses": [
        "172.16.112.218",
        "192.168.0.215"
      ],
      "status": "ACTIVE",
      "task_state": "",
      "tenant_id": "openstack",
      "type": "render-desktop",
      "updated": "2012-09-07T16:56:37Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
