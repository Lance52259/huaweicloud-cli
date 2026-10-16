# ListConnectionsAllInstances

当您的二层连接创建成功后，您可以通过调用此接口查询租户所有二层连接信息列表。

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/l2cg/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    - 参数解释：二层连接资源ID。二层连接创建成功后，会生成一个ID，是二层连接对应的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance_id
    optional    string    query    - 参数解释：ESW资源ID。ESW创建成功后，会生成一个ESW ID，是ESW对应的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --limit
    optional    integer    query    - 参数解释：分页查询每页返回的记录个数。
    - 约束限制：limit需要和marker配合使用，详细规则请见marker的参数说明。
    - 取值范围：0~2^31-1。
    - 默认取值：2000。
  --marker
    optional    string    query    - 参数解释：分页查询的起始资源ID，表示从指定资源的下一条记录开始查询。
    - 约束限制：marker需要和limit配合使用。
      - 若不传入marker和limit参数，查询结果返回第一页全部资源记录。
      - 若不传入marker参数，limit为10，查询结果返回第1~10条资源记录。
      - 若marker为第10条记录的资源ID，limit为10，查询结果返回第11~20条资源记录。
      - 若marker为第10条记录的资源ID，不传入limit参数，查询结果返回第11~2000条（limit默认值2000）资源记录。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --name
    optional    string    query    - 参数解释：二层连接的名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --virsubnet_id
    optional    string    query    - 参数解释：二层连接关联的二层子网ID。
    - 约束限制：
      - 需要使用本租户下可操作的子网资源的ID；此值即为子网详情中的“网络ID”参数值。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --vpc_id
    optional    string    query    - 参数解释：ESW所在VPC资源ID。
    - 约束限制：
      - 需要使用本租户下可操作的VPC资源的ID。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 请求示例

1. 执行 `hcloud ESW ListConnectionsAllInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ESW ListConnectionsAllInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "instance_id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "virsubnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud ESW ListConnectionsAllInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    - 参数解释：请求的唯一标识。
    - 约束限制：UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  page_info.next_marker
    string    - 参数解释：当前页的最后一条记录，最后一页时无next_marker字段。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  page_info.previous_marker
    string    - 参数解释：分页查询起始的资源ID，为空时查询第一页。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  page_info.current_count
    integer    - 参数解释：当前页记录总数。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].fixed_ips.[N]
    array<string>    - 参数解释：下联面网口主备IP；ESW实例在本端二层子网中占用的主备接口IP。
    - 约束限制：字符串列表，只能设置两个字符串，且每个字符串内容应该是标准IPv4格式；IP必须在二层子网网段范围内。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].id
    string    - 参数解释：二层连接的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].instance_id
    string    - 参数解释：ESW实例的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].name
    string    - 参数解释：二层连接的名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].project_id
    string    - 参数解释：ESW实例所属项目ID。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].remote_infos.[N].segmentation_id
    integer    - 参数解释：二层连接的隧道号，对应VXLAN网络标识VNI。
    - 约束限制：需与对端VXLAN设置的VNI保持一致。
    - 取值范围：1-16777216。
    - 默认取值：不涉及。
  connections.[N].remote_infos.[N].tunnel_ip
    string    - 参数解释：ESW实例的远端隧道IP。
    - 约束限制：不能与已存在的子网IP冲突。
    - 取值范围：标准的IPv4格式，例：192.168.1.1。
    - 默认取值：不涉及。
  connections.[N].remote_infos.[N].tunnel_port
    integer    - 参数解释：二层连接的远端隧道端口。
    - 约束限制：不涉及。
    - 取值范围：4789。
    - 默认取值：不涉及。
  connections.[N].remote_infos.[N].tunnel_type
    string    - 参数解释：ESW实例的隧道协议类型。
    - 约束限制：不涉及。
    - 取值范围：vxlan。
    - 默认取值：不涉及。
  connections.[N].status
    string    - 参数解释：二层连接的状态。
    - 约束限制：不涉及。
    - 取值范围：
      - pending：准备中
      - connected：已连接
      - disconnect：未连接
      - failed：创建失败
      - abnormal：异常
    - 默认取值：不涉及。
  connections.[N].virsubnet_id
    string    - 参数解释：二层连接关联的二层子网ID。
    - 约束限制：
      - 需要使用本租户下可操作的子网资源的ID；此值即为子网详情中的“网络ID”参数值。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].vpc_id
    string    - 参数解释：ESW所在VPC资源ID。
    - 约束限制：
      - 需要使用本租户下可操作的VPC资源的ID。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].created_at
    string    - 参数解释：二层连接创建时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connections.[N].updated_at
    string    - 参数解释：二层连接更新时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "created_at": "2025-06-24T06:09:03Z",
      "fixed_ips": [
        "192.168.1.170",
        "192.168.1.140"
      ],
      "id": "9cb4f6bd-89a0-4633-b53e-c333b8c9277f",
      "instance_id": "16b2eea7-5935-445d-8410-083b7064b939",
      "name": "l2conn-ba19",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "remote_infos": [
        {
          "segmentation_id": 6790,
          "tunnel_ip": "192.168.4.202",
          "tunnel_port": 4789,
          "tunnel_type": "vxlan"
        }
      ],
      "status": "disconnect",
      "updated_at": "2025-08-22T02:30:50Z",
      "virsubnet_id": "7ef08d1e-6e82-4133-9147-5dde6a50ee90",
      "vpc_id": "41829b5e-66c0-4928-a3d4-f4570ce81d8f"
    },
    {
      "created_at": "2025-08-22T02:53:04Z",
      "fixed_ips": [
        "192.168.1.158",
        "192.168.1.42"
      ],
      "id": "d5a0c32d-e52d-48d8-8afb-ee9975618ba3",
      "instance_id": "a14aa233-3ac1-4218-8d85-b168a6c1b6df",
      "name": "l2conn-89a4",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "remote_infos": [
        {
          "segmentation_id": 9732,
          "tunnel_ip": "192.168.0.76",
          "tunnel_port": 4789,
          "tunnel_type": "vxlan"
        }
      ],
      "status": "disconnect",
      "updated_at": "2025-08-22T02:53:18Z",
      "virsubnet_id": "be272d7a-5111-451a-af8b-09b673b1a7e9",
      "vpc_id": "a36e12f4-b490-4b85-bf41-dc61f8f4f4d7"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "9cb4f6bd-89a0-4633-b53e-c333b8c9277f"
  },
  "request_id": "d3301f85b4951cce72aa30e6deae7022"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
