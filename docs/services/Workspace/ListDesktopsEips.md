# ListDesktopsEips

查询已绑定桌面和未绑定的EIP。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/eips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --address
    optional    string    query    EIP地址。
  --desktop_id
    optional    string    query    桌面ID。
  --desktop_name
    optional    string    query    桌面名称。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。如果不指定，则返回所有符合条件的记录。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --state
    optional    string    query    EIP绑定状态。
    - bind：表示已绑定的EIP。
    - unbind：表示未绑定的EIP。
  --user_name
    optional    string    query    桌面所属用户。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopsEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopsEips --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "desktop_id": "value",
    "desktop_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "state": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ListDesktopsEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eips.[N].id
    string    EIP的id。
  eips.[N].address
    string    EIP地址。
  eips.[N].bandwidth_size
    integer    带宽大小。
  eips.[N].eip_charge_mode
    string    traffic（按流量计费），bandwidth（按带宽计费）。
  eips.[N].create_time
    string    创建时间，格式为：yyyy-MM-ddTHH:mm:ssZ。
  eips.[N].attached_desktop_id
    string    绑定的桌面id。
  eips.[N].attached_desktop_name
    string    绑定的桌面名称。
  eips.[N].enterprise_project_id
    string    企业项目ID。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eips": [
    {
      "address": "string",
      "attached_desktop_id": "string",
      "attached_desktop_name": "string",
      "bandwidth_size": 2000,
      "create_time": "string",
      "eip_charge_mode": "string",
      "enterprise_project_id": "string",
      "id": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
