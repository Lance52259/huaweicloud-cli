# ListDatasourceConnections

该API用于查询该用户已创建的DLI资源组网络连接列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration/instances/{{instance_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --limit
    optional    integer    query    查询最大连接个数，默认100。
  --name
    optional    string    query    连接名称，精确匹配。
  --offset
    optional    integer    query    查询结果偏移量，默认为0（连接以创建时间进行排序）。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDatasourceConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDatasourceConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListDatasourceConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。"true"表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  connections.[N].id
    string    连接ID，用于标识资源组网络连接的UUID。
  connections.[N].name
    string    创建连接时，用户自定义的连接名称。
  connections.[N].status
    string    连接状态，包括以下三种状态：
    NORMAL：正常
    ABNORMAL：异常
    FAILED：失败
  connections.[N].available_cluster_info.[N].peer_id
    string    对等连接ID。
  connections.[N].available_cluster_info.[N].status
    string    连接状态。
    CREATING：资源组网络连接正在创建中；
    ACTIVE：资源组网络连接创建成功，与目的地址连接正常；
    FAILED：资源组网络连接创建失败。
  connections.[N].available_cluster_info.[N].name
    string    集群名称。
  connections.[N].available_cluster_info.[N].err_msg
    string    状态为失败时的详细报错信息。
  connections.[N].available_cluster_info.[N].update_time
    integer    更新时间。
  connections.[N].dest_vpc_id
    string    对应服务的虚拟私有云标识。
  connections.[N].dest_network_id
    string    对应服务的子网网络标识。
  connections.[N].create_time
    integer    创建连接的时间。为UTC的时间戳。
  connections.[N].hosts.[N].name
    string    自定义主机名称。长度128，数字字母下划线("_")横杠("-")句点(".")组成，字母开头。
  connections.[N].hosts.[N].ip
    string    主机对应的IPv4地址。
  connections.[N].routes.[N].name
    string    路由名称，长度限制：1-64个字符。
  connections.[N].routes.[N].cidr
    string    路由网段范围。
  connections.[N].routes.[N].create_time
    integer    创建路由时间。
  count
    integer    返回的资源组网络连接个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "available_cluster_info": [
        {
          "err_msg": "",
          "name": "resource_mode_1",
          "peer_id": "d2ae6628-fa37-4e04-806d-c59c497492d1",
          "status": "ACTIVE",
          "update_time": 1566889577861
        }
      ],
      "create_time": 1566888011125,
      "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
      "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
      "hosts": [
        {
          "ip": "192.168.0.2",
          "name": "ecs-97f8-0001"
        }
      ],
      "id": "4c693ecc-bab8-4113-a838-129cedc9a563",
      "name": "withvpc",
      "routes": [
        {
          "cidr": "192.168.55.0/24",
          "create_time": 1516952710740,
          "name": "route-0001"
        }
      ],
      "status": "NORMAL"
    }
  ],
  "count": 1,
  "is_success": true,
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DMR.00002",
  "error_msg": "参数错误。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
