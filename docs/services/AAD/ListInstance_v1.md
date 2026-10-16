# ListInstance

查询高防实例列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/aad/instances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AAD ListInstance/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    实例总数
  items.[N].instance_id
    string    实例ID
  items.[N].instance_name
    string    实例名
  items.[N].ips.[N].ip_id
    string    IP ID
  items.[N].ips.[N].ip
    string    IP
  items.[N].ips.[N].basic_bandwidth
    integer    保底带宽
  items.[N].ips.[N].elastic_bandwidth
    integer    弹性带宽
  items.[N].ips.[N].ip_status
    integer    IP状态
  items.[N].expire_time
    integer    实例过期时间
  items.[N].service_bandwidth
    integer    业务带宽
  items.[N].instance_status
    integer    实例状态
  items.[N].enterprise_project_id
    string    企业项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "enterprise_project_id": "0",
      "expire_time": 1675926787000,
      "instance_id": "74acXXXX-XXXX-XXXX-XXXX-XXXXd012",
      "instance_name": "example 1",
      "instance_status": 0,
      "ips": [
        {
          "basic_bandwidth": 10,
          "elastic_bandwidth": 20,
          "ip": "103.239.246.6",
          "ip_id": "4f1XXXX-XXXX-XXXX-XXXX-XXXXd4b1",
          "ip_status": 0
        }
      ],
      "service_bandwidth": 0
    },
    {
      "enterprise_project_id": "0",
      "expire_time": 1674909266000,
      "instance_id": "6a7fXXXX-XXXX-XXXX-XXXX-XXXXd4a6",
      "instance_name": "example 2",
      "instance_status": 0,
      "ips": [
        {
          "basic_bandwidth": 20,
          "elastic_bandwidth": 30,
          "ip": "103.239.246.156",
          "ip_id": "d6f9XXXX-XXXX-XXXX-XXXX-XXXXd4b1",
          "ip_status": 0
        }
      ],
      "service_bandwidth": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
