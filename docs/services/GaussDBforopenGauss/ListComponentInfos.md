# ListComponentInfos

查询实例的组件列表

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/components`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --availability_zone_id
    optional    string    query    主组件所在可用区编号，筛选符合条件的组件，默认为ALL，查询实例所有可用区上的节点的组件信息。
    当调用接口传入可用区编号时：
      相对于DN组件，会查询出的DN分片中的主组件在该可用区上的这个分片的所有副本的组件信息。
      相对于CN组件，CN组件没有主备关系，会查询出该可用区上的CN组件信息。
      相对于其他组件，会查询该可用区上有没有某个组件类型的主组件，有则会返回该组件类型的所有组件信息，没有则不返回该组件类型的信息。
  --component_type
    optional    string    query    组件类型，过滤拿到需要的组件类型的组件信息，默认为ALL，传参数会查询对应组件信息。
    枚举值：
      "ALL": 查询所有组件类型。
      "CN": 查询CN组件类型。
      "DN": 查询DN组件类型。
      "CM": 查询CMS组件类型。
      "GTM": 查询GTM组件类型。
      "ETCD": 查询ETCD组件类型。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListComponentInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListComponentInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "component_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListComponentInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].id
    string    节点ID。
  nodes.[N].name
    string    节点名字。
  nodes.[N].availability_zone_id
    string    节点所在可用区编码。
  nodes.[N].description
    string    可用区描述信息。
  nodes.[N].status
    string    节点状态。
  nodes.[N].components.[N].id
    string    组件id，当组件类型为DN，组件id为6001，则对应的值为dn_6001。
  nodes.[N].components.[N].role
    string    节点类型，取值为“master”、“slave”，分别对应于主节点、备节点。
  nodes.[N].components.[N].status
    string    组件状态。
    Primary：该组件为主。
    Normal：该组件状态正常。
    Down：该组件处于宕机状态。
    Standby：该组件为备。
    StateFollower：该ETCD为备。
    StateLeader：该ETCD为主。
    StateCandidate：该ETCD为仲裁。
  nodes.[N].components.[N].distributed_id
    string    分组id，只有dn组件有分组id，用于区分是否是同一个分片下的组件。其他组件为空字符串。
  nodes.[N].components.[N].type
    string    节点类型，包括：DN, CN, GTM, CM, ETCD。
  nodes.[N].components.[N].detail
    string    详情。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nodes": [
    {
      "availability_zone_id": "cn-southwest-244a",
      "components": [
        {
          "detail": "",
          "distributed_id": "",
          "id": "cm_1",
          "role": "master",
          "status": "Primary",
          "type": "CM"
        },
        {
          "detail": "",
          "distributed_id": "",
          "id": "etcd_7001",
          "role": "master",
          "status": "StateLeader",
          "type": "ETCD"
        },
        {
          "detail": "Normal",
          "distributed_id": "60011",
          "id": "dn_6001",
          "role": "master",
          "status": "Primary",
          "type": "DN"
        }
      ],
      "description": "az1",
      "id": "7d19f72f8f514564bd92962a6fbddb7dno14",
      "name": "gauss-9e1a_root_0",
      "status": "normal"
    },
    {
      "availability_zone_id": "cn-southwest-244a",
      "components": [
        {
          "detail": "",
          "distributed_id": "",
          "id": "cm_3",
          "role": "slave",
          "status": "Standby",
          "type": "CM"
        },
        {
          "detail": "",
          "distributed_id": "",
          "id": "etcd_7003",
          "role": "slave",
          "status": "StateFollower",
          "type": "ETCD"
        },
        {
          "detail": "Normal",
          "distributed_id": "60011",
          "id": "dn_6003",
          "role": "slave",
          "status": "Standby",
          "type": "DN"
        }
      ],
      "description": "az1",
      "id": "aafc2e14234d4c9eadb481fb0a09a865no14",
      "name": "gauss-9e1a_root_2",
      "status": "normal"
    },
    {
      "availability_zone_id": "cn-southwest-244a",
      "components": [
        {
          "detail": "Normal",
          "distributed_id": "",
          "id": "cm_3",
          "role": "slave",
          "status": "Standby",
          "type": "DN"
        },
        {
          "detail": "Normal",
          "distributed_id": "",
          "id": "etcd_7003",
          "role": "slave",
          "status": "StateFollower",
          "type": "DN"
        },
        {
          "detail": "Normal",
          "distributed_id": "60011",
          "id": "dn_6003",
          "role": "slave",
          "status": "Standby",
          "type": "DN"
        }
      ],
      "description": "az1",
      "id": "d6c6c6e6b48c41d79d99d7240751d744no14",
      "name": "gauss-9e1a_root_1",
      "status": "normal"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
