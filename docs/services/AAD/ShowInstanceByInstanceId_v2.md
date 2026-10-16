# ShowInstanceByInstanceId

查询实例详情

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/instances/{{instance_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
```

## 请求示例

```bash
hcloud AAD ShowInstanceByInstanceId/v2 --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_name
    string    实例名称
  enterprise_project_id
    string    企业项目id
  version
    string    版本
  expire_time
    integer    过期时间
  create_time
    integer    创建时间
  current_time
    integer    当前时间
  product_spec_data.product_uuid
    string    产品规格UUID
  product_spec_data.isp_spec
    string    套餐线路
  product_spec_data.data_center
    string    机房
  product_spec_data.spec_type
    integer    产品规格类型
  product_spec_data.basic_bandwidth
    integer    保底带宽值
  product_spec_data.elastic_bandwidth
    integer    弹性带宽值
  product_spec_data.service_bandwidth
    integer    业务带宽值
  product_spec_data.port_num
    integer    端口数
  product_spec_data.bind_domain_num
    integer    域名数
  product_spec_data.elastic_service_bandwidth
    integer    弹性业务带宽值
  product_spec_data.elastic_service_bandwidth_type
    integer    弹性业务带宽类型
  product_spec_data.main_resource_type
    string    主资源类型
  product_spec_data.main_resource_spec_code
    string    主资源规格编码
  product_spec_data.main_resource_product_id
    string    主资源产品id
  instance_config.tags.[N]
    array<string>    实例级别标签
  instance_config.freeze_type.[N]
    array<integer>    冻结类型
  elastic_service_bw_update_enable
    boolean    弹性业务带宽是否可更新
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 80,
  "current_time": 63,
  "elastic_service_bw_update_enable": true,
  "enterprise_project_id": "test_cce65e0bd4d7",
  "expire_time": 80,
  "instance_config": "string",
  "instance_name": "test_2756c0f5a2e9",
  "product_spec_data": {
    "basic_bandwidth": 9,
    "bind_domain_num": 93,
    "data_center": "test_d660b67c4c57",
    "elastic_bandwidth": 89,
    "elastic_service_bandwidth": 77,
    "elastic_service_bandwidth_type": 20,
    "isp_spec": "test_5e9a73ecb661",
    "main_resource_product_id": "test_e5ba6b4ba13e",
    "main_resource_spec_code": "test_9f7735358328",
    "main_resource_type": "test_0943b1442e3e",
    "port_num": 54,
    "product_uuid": "test_5b9e354b9ff0",
    "service_bandwidth": 20,
    "spec_type": 60
  },
  "version": "test_42e60da60b5e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
