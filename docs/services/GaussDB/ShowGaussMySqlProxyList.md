# ShowGaussMySqlProxyList

查询数据库代理信息列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowGaussMySqlProxyList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlProxyList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowGaussMySqlProxyList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "proxy_list": [
    {
      "htap_nodes": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "可用区1"
          }
        ],
        "id": "d23535333138462880bfa1838fdfced2no17",
        "instance_id": "517ea793ab91438cbfcd9c4b1c958b1ein17",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node03",
        "status": "ACTIVE",
        "weight": 100
      },
      "master_node": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "可用区1"
          }
        ],
        "id": "c01a5645eb2c4fb6a9373542f5366e50no07",
        "instance_id": "7a871d6d494e4327ad2e326afb591108in07",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node01",
        "status": "ACTIVE",
        "weight": 0
      },
      "proxy": {
        "address": "192.168.125.69",
        "balance_route_mode_enabled": true,
        "connection_pool_type": "SESSION",
        "consistence_mode": "session",
        "created": "2022-07-14T16:26:58+0800",
        "delay_threshold_in_seconds": 30,
        "eip": "192.168.125.50",
        "elb_vip": "192.168.125.60",
        "mode": "Cluster",
        "name": "proxy-name",
        "new_node_auto_add_status": "ON",
        "new_node_weight": 100,
        "node_num": 2,
        "nodes": [
          {
            "az_code": "az1xahz",
            "frozen_flag": 0,
            "id": "db53a238a02240c49365e72e284a4890pn01",
            "name": "PROXY-2e7cf21d14794bafab623a334efd9ad8po01_0",
            "role": "master",
            "status": "ACTIVE"
          }
        ],
        "pool_id": "2e7cf21d14794bafab623a334efd9ad8po01",
        "pool_status": "ACTIVE",
        "port": 3306,
        "ram": 8,
        "route_mode": 1,
        "status": "ACTIVE",
        "subnet_id": "6991d82d-9166-4aff-a1fa-d2a8748b7084",
        "support_ap_node": "false;",
        "switch_connection_pool_type_enabled": true,
        "transaction_split": "OFF",
        "type": "readwrite",
        "updated": "2022-07-18T09:24:18+0800",
        "vcpus": 4
      },
      "readonly_nodes": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "可用区1"
          }
        ],
        "id": "d23535333138462880bfa1838fdfced2no07",
        "instance_id": "7a871d6d494e4327ad2e326afb591108in07",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node02",
        "status": "ACTIVE",
        "weight": 100
      }
    }
  ]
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
