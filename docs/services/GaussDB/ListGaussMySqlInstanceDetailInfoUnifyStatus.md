# ListGaussMySqlInstanceDetailInfoUnifyStatus

批量查询实例详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/details`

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
  --instance_ids
    required    string    query    实例ID，严格匹配UUID规则。最多同时输入20个实例ID，用英文逗号分隔。
```

## 请求示例

```bash
hcloud GaussDB ListGaussMySqlInstanceDetailInfoUnifyStatus --cli-profile=profileName --project_id=value --instance_ids=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "alias": "",
      "az_mode": "single",
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "backup_used_space": 0.24,
      "charge_info": {
        "charge_mode": "postPaid",
        "order_id": ""
      },
      "configuration_id": "53570e0de54e40c5a15f331aa5sd2176pr07",
      "created": "2022-07-14T16:26:58+0800",
      "datastore": {
        "kernel_version": "2.0.29.1",
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "db_user_name": "root",
      "dedicated_resource_id": "",
      "enterprise_project_id": 0,
      "id": "11684a0e59e94bceba7880d58cfb07b5in07",
      "maintenance_window": "18:00-22:00",
      "master_az_code": "az1",
      "name": "gaussdb-mysql-instance01",
      "node_count": 2,
      "nodes": [
        {
          "az_code": "az1xahz",
          "created": "2022-07-14T16:26:58+0800",
          "flavor_id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
          "flavor_ref": "gaussdb.mysql.xlarge.arm.4",
          "id": "799a0f2fa49a4151bf9f7063c1fbba36no07",
          "max_connections": 1500,
          "name": "gauss-d616-lb07_node01",
          "need_restart": false,
          "port": 3306,
          "priority": 1,
          "private_read_ips": [
            "192.168.0.163"
          ],
          "ram": 4,
          "region_code": "cn-xianhz-1",
          "status": "normal",
          "type": "master",
          "updated": "2022-07-18T09:24:18+0800",
          "vcpus": 1,
          "volume": {
            "type": "POOL",
            "used": 0.07
          }
        },
        {
          "az_code": "az1xahz",
          "created": "2022-07-14T16:26:58+0800",
          "flavor_id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
          "flavor_ref": "gaussdb.mysql.xlarge.arm.4",
          "id": "799a0f2fa49a4151bf9f7063c1fbba35no07",
          "max_connections": 1500,
          "name": "gauss-d616-lb07_node02",
          "need_restart": false,
          "port": 3306,
          "priority": 1,
          "private_read_ips": [
            "192.168.0.162"
          ],
          "ram": 4,
          "region_code": "cn-xianhz-1",
          "status": "normal",
          "type": "slave",
          "updated": "2022-07-18T09:36:18+0800",
          "vcpus": 1,
          "volume": {
            "type": "POOL",
            "used": 0.07
          }
        }
      ],
      "port": 3306,
      "private_dns_names": [
        "11684a0e59e94bceba7880d58cfb07b5in07.internal.cn-xianhz-1.gaussdbformysql.myhuaweicloud.com"
      ],
      "private_write_ips": [
        "192.168.0.142"
      ],
      "project_id": "3cedfc54-b105-4652-a4e0-847b11576628",
      "proxies": [
        {
          "address": "192.168.10.76",
          "name": "proxy-name",
          "pool_id": "dab1cfc5150c4d1ca0e8c6596bfc0d8cpo01"
        }
      ],
      "public_ips": "10.154.219.187",
      "security_group_id": "fc577a1a-f202-424a-977f-24faec3fdd55",
      "status": "normal",
      "subnet_id": "c1cfa53c-65d3-431e-8552-326bf310c7ad",
      "tags": [],
      "time_zone": "UTC+08:00",
      "type": "Cluster",
      "updated": "2022-07-18T14:20:33+0800",
      "vpc_id": "3cedfc54-b105-4652-a4e0-847b11576b58"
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
