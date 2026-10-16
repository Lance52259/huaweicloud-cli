# ListOtherResource

资源纳管，列表查询资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/other-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    分页查询每页显示的条目数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，在1-500范围。
    **默认取值：**
    不涉及。
  --agent_state
    optional    string    query    **参数解释：**
    agent状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ONLINE：运行中。
    - OFFLINE：异常。
    - INSTALLING：安装中。
    - FAILED：安装失败。
    - UNINSTALLED：已卸载。
    - null：未安装。
    **默认取值：**
    不涉及。
  --create_since
    optional    string    query    **参数解释：**
    创建时间中的开始日期，参考ISO8601标准格式。
    **约束限制：**
    开始日期和结束日期，至少有一个日期存在。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --create_until
    optional    string    query    **参数解释：**
    创建时间中的结束日期，参考ISO8601标准格式。
    **约束限制：**
    开始日期和结束日期，至少有一个日期存在。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id_list
    optional    array<string>    query    **参数解释：**
    资源id组成的id列表，可以不传。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --ip
    optional    string    query    **参数解释：**
    私有ip。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --marker
    optional    string    query    **参数解释：**
    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name_list
    optional    array<string>    query    **参数解释：**
    资源名称，支持模糊查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    string    query    **参数解释：**
    分页查询偏移量，表示从此偏移量开始查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-2147483647。
    **默认取值：**
    0。
  --os_type
    optional    string    query    **参数解释：**
    操作系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    - windows：windows操作系统类型。
    - linux：linux操作系统类型。
    **默认取值：**
    不涉及。
  --os_version_list
    optional    string    query    **参数解释：**
    OS版本。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --region_id
    optional    string    query    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    关联的区域region的id。
    **默认取值：**
    不涉及。
  --show_associated_groups
    optional    string    query    **参数解释：**
    显示关联应用。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：显示关联应用信息。
    - false：不显示关联应用信息。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    资源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - vm：虚拟机。
    - PM：物理机。
    - Middleware：中间件设备。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC ListOtherResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListOtherResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agent_state": "value",
    "create_since": "value",
    "create_until": "value",
    "id_list": [
      "value1"
    ],
    "ip": "value",
    "limit": 1,
    "marker": "value",
    "name_list": [
      "value1"
    ],
    "offset": "value",
    "os_type": "value",
    "os_version_list": "value",
    "region_id": "value",
    "show_associated_groups": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ListOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    CMDB生成的资源uuid。
    **取值范围：**
    不涉及。
  [N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    字符串，长度32个字符。
  [N].resource_id
    string    **参数解释：**
    资源id。
    **取值范围：**
    字符串，长度36个字符。
  [N].name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    字符串，长度3到50个字符串。
  [N].type
    string    **参数解释：**
    资源类型。
    **取值范围：**
    - vm：虚拟机。
    - PM：物理机。
    - Middleware：中间件设备。
  [N].is_delegated
    boolean    **参数解释：**
    是否已托管。
    **取值范围：**
    - true：已经托管。
    - false：未托管。
  [N].region_id
    string    **参数解释：**
    区域id。
    **取值范围：**
    字符串，长度在0到64个字符之间。
  [N].inner_ip
    string    **参数解释：**
    资源内网ip。
    **取值范围：**
    不涉及。
  [N].zone_id
    string    **参数解释：**
    可用区id。
    **取值范围：**
    不涉及。
  [N].is_host
    boolean    **参数解释：**
    是否为主机。
    **取值范围：**
    - true：为主机。
    - false： 非主机。
  [N].agent_id
    string    **参数解释：**
    uniagent的id值。
    **取值范围：**
    不涉及。
  [N].agent_state
    string    **参数解释：**
    uniagent的状态。
    **取值范围：**
    - ONLINE：运行中。
    - OFFLINE：异常。
    - INSTALLING：安装中。
    - FAILED：安装失败。
    - UNINSTALLED：已卸载。
    - null：未安装。
  [N].datasource
    string    **参数解释：**
    云厂商账户id。
    **取值范围：**
    字符串，长度在0到24个字符之间。
  [N].description
    string    **参数解释：**
    描述。
    **取值范围：**
    字符串，长度在1到256个字符之间。
  [N].properties.{*}
    object    **参数解释：**
    属性信息。
    **取值范围：**
    不涉及。
  [N].ingest_properties.{*}
    object    **参数解释：**
    数据采集属性，描述视图系统采集该资源时所记录的附加信息。
    **取值范围：**
    不涉及。
  [N].xrn
    string    **参数解释：**
    设备标识。
    **取值范围：**
    字符串，长度3到50个字符之间。
  [N].is_associate_group
    boolean    **参数解释：**
    是否已被指定分组关联。
    **取值范围：**
    - true：已被指定分组关联。
    - false：未被指定分组关联。
  [N].associated_group_list.[N]
    array<string>    **参数解释：**
    资源所关联的分组信息组成的列表。
    **取值范围：**
    不涉及。
  [N].create_time
    string    **参数解释：**
    创建时间，参考ISO8601标准格式。
    **取值范围：**
    不涉及。
  [N].update_time
    string    **参数解释：**
    更新时间，参考ISO8601标准格式。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "agent_id": null,
      "agent_state": null,
      "associated_group_list": null,
      "create_time": "2025-03-18T14:09:54.961+00:00",
      "datasource": null,
      "description": "6编辑描述03",
      "domain_id": "8e383bcc187f4aaf9426e4157805dd7f",
      "id": "67d97eb2ac5c383d5aad24ab",
      "ingest_properties": null,
      "inner_ip": null,
      "is_associate_group": null,
      "is_delegated": false,
      "is_host": true,
      "name": "jyfk_vm_03",
      "properties": {
        "ecsId": null,
        "middlewareId": null,
        "osType": "LINUX",
        "privateIp": "192.168.167.135"
      },
      "region_id": "testregion",
      "resource_id": null,
      "type": "VM",
      "update_time": "2025-04-08T08:22:50.716+00:00",
      "xrn": "jyfk_vm_03",
      "zone_id": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
