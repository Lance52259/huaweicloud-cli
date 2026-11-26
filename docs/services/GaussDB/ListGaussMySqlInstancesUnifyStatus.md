# ListGaussMySqlInstancesUnifyStatus

根据指定条件查询实例列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --datastore_type
    optional    string    query    数据库类型，现在只支持gaussdb-mysql。
  --id
    optional    string    query    实例ID。
    “\*”为系统保留字符，如果id是以“\*”起始，表示按照“\*”后面的值模糊匹配，否则，按照id精确匹配查询。不能只传入“\*”。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --name
    optional    string    query    实例名称。
    
    “\*”为系统保留字符，如果name是以“\*”起始，表示按照“\*”后面的值模糊匹配，否则，按照name精确匹配查询。不能只传入“\*”。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --private_ip
    optional    string    query    读写内网IP地址。
  --proxy_ip
    optional    string    query    读写分离IP地址。
  --readonly_private_ip
    optional    string    query    读内网IP地址。
  --subnet_id
    optional    string    query    子网的网络ID信息。
  --tags
    optional    string    query    根据实例标签键值对进行查询。
    - {key}表示标签键。
    - {value}表示标签值。
    
    如果同时使用多个标签键值对进行查询，中间使用逗号分隔开，表示查询同时包含指定标签键值对的实例。key不能重复，key之间是与的关系。
  --type
    optional    string    query    按照实例类型查询。目前仅支持Cluster。
  --vpc_id
    optional    string    query    虚拟私有云ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "private_ip": "value",
    "proxy_ip": "value",
    "readonly_private_ip": "value",
    "subnet_id": "value",
    "tags": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2018-08-20T02:33:49_0800",
      "datastore": {
        "kernel_version": "2.0.29.1",
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "db_user_name": "root",
      "enterprise_project_id": 0,
      "flavor_info": {
        "ram": 16,
        "vcpus": 8
      },
      "flavor_ref": "gaussdb.mysql.c3.small.4",
      "id": "61a4ea66210545909d74a05c27a7179ein07",
      "name": "gaussdb-mysql-instance01",
      "port": 3306,
      "private_ips": [
        "192.168.0.142"
      ],
      "proxy_ips": [
        "192.168.0.15"
      ],
      "readonly_private_ips": [
        "192.168.0.228",
        "192.168.0.165"
      ],
      "region": "cn-north-4",
      "security_group_id": "fc577a1a-f202-424a-977f-24faec3fdd55",
      "status": "normal",
      "subnet_id": "c1cfa53c-65d3-431e-8552-326bf310c7ad",
      "tags": [
        {
          "key": "taurusKey1",
          "value": "value1"
        }
      ],
      "time_zone": "UTC",
      "type": "Cluster",
      "updated": "2018-08-20T02:33:49_0800",
      "volume": {
        "size": 100,
        "type": "POOL"
      },
      "vpc_id": "3cedfc54-b105-4652-a4e0-847b11576b58"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
