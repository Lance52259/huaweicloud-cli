# ListDesktops

该接口用于查询桌面虚拟机列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --computer_name
    optional    string    query    桌面名。
  --desktop_id
    optional    array<string>    query    桌面id，当前最多支持100个桌面id进行查询。
  --desktop_ip
    optional    string    query    桌面IP地址。
  --desktop_type
    optional    string    query    桌面类型，为空时查所有桌面。查询多个类型时用,隔开。
    - DEDICATED：普通桌面，包括专享桌面、专属桌面等。
    - SHARED: 多用户共享桌面。
  --domain_status
    optional    integer    query    加域状态。|-
    1 正常。
    2 脱域。
    3 未上报。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --is_share_desktop
    optional    boolean    query    是否为协同桌面。
  --limit
    optional    integer    query    用于分页查询，取值范围0-1000，默认值1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --pool_id
    optional    string    query    桌面池ID,多个桌面池ID用逗号隔开。
  --status
    optional    string    query    桌面的运行状态。
  --subnet_id
    optional    string    query    桌面的子网ID。
  --tag
    optional    string    query    桌面的标签。样例：
    - key1=value1。
    - key1=value1，key2=value2。
  --user_name
    optional    array<string>    query    桌面所属用户，支持根据用户名模糊查询。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktops --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "desktop_id": [
      "value1"
    ],
    "desktop_ip": "value",
    "desktop_type": "value",
    "domain_status": 1,
    "enterprise_project_id": "value",
    "is_share_desktop": true,
    "limit": 1,
    "offset": 1,
    "pool_id": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_name": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  desktops.[N].domain_id
    string    domainId。
  desktops.[N].project_id
    string    项目id。
  desktops.[N].desktop_id
    string    桌面ID。
  desktops.[N].computer_name
    string    桌面名。
  desktops.[N].os_host_name
    string    系统计算机名。
  desktops.[N].created
    string    创建时间。
  desktops.[N].ip_address
    string    桌面ip地址。
  desktops.[N].user_name
    string    用户名。
  desktops.[N].attach_user_infos.[N].user_id
    string    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  desktops.[N].attach_user_infos.[N].user_name
    string    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  desktops.[N].attach_user_infos.[N].domain
    string    用户所属域。
  desktops.[N].attach_user_infos.[N].user_group
    string    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  desktops.[N].attach_user_infos.[N].type
    string    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
  desktops.[N].user_group
    string    权限组。
  desktops.[N].sid
    string    桌面的SID信息。
  desktops.[N].ou_name
    string    ou名称。
  desktops.[N].enterprise_project_id
    string    企业项目ID。
  desktops.[N].tags.[N].key
    string    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  desktops.[N].tags.[N].value
    string    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  desktops.[N].in_maintenance_mode
    boolean    是否处于管理员维护模式。
  desktops.[N].share_resource_sku
    string    桌面协同资源SKU码。
  desktops.[N].desktop_type
    string    桌面类型。
  desktops.[N].desktop_detail_type
    string    桌面详细类型
  desktops.[N].subnet_id
    string    桌面的子网ID。
  desktops.[N].bill_resource_id
    string    桌面计费资源ID。
  desktops.[N].status
    string    桌面的运行状态。
  desktops.[N].task_status
    string    桌面的任务状态。
  desktops.[N].availability_zone
    string    所属的可用区。
  desktops.[N].connect_status
    string    桌面的连接状态
  desktops.[N].pool_id
    string    桌面池id。
  desktops.[N].domain_status
    integer    加域状态。|-
    1 正常。
    2 脱域。
    3 未上报。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktops": [
    {
      "computer_name": "ZRYUAN107",
      "created": "2022-02-23 04:02:07",
      "desktop_id": "a6f6e2d1-cc62-46f3-865b-9ae6ae0afde0",
      "in_maintenance_mode": false,
      "ip_address": "10.0.9.25",
      "share_resource_sku": "workspace.collaborativedesktop.6party.standard",
      "sid": "3db90102-d11d-4d13-9a96-104696d3c6a3",
      "user_group": "administrators",
      "user_name": "zryuan1"
    },
    {
      "computer_name": "CHENYC01",
      "created": "2022-02-22 12:14:59",
      "desktop_id": "248077ea-bb64-4e58-b5e8-6b686600920e",
      "in_maintenance_mode": true,
      "ip_address": "10.0.9.103",
      "share_resource_sku": "workspace.collaborativedesktop.6party.standard",
      "sid": "352cf09d-ee15-4ef1-aa49-8d673972b4e6",
      "user_group": "administrators",
      "user_name": "chenyc"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
