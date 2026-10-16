# ShowMetering

获取询价接口的参数。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/metering`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowMetering/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_info_list.[N].id
    string    ID标识，同一次询价中不能重复，用于标识返回询价结果和请求的映射关系。
  product_info_list.[N].cloud_service_type
    string    用户购买云服务产品的云服务类型，例如EC2，云服务类型为hws.service.type.ec2。
    取值：hws.service.type.drs
  product_info_list.[N].resource_type
    string    用户购买云服务产品的资源类型，例如EC2中的VM，资源类型为hws.resource.type.vm。
    hws.resource.type.drs.instance：instance（实例）
    hws.resource.type.drs.vm：vm（虚机）
    hws.resource.type.drs.volume：volume（磁盘）
    dbs.instanceName：instanceName（实例名称--适配DT）
    hws.resource.type.drs.flow：flow（DRS流量费）
    dbs.tag：tag（用户标签）
    dbs.enterpriseProjectId：enterpriseProjectId（企业项目）
  product_info_list.[N].resource_spec_code
    string    用户购买云服务产品的资源规格，例如VM的小型规格，资源规格为m1.tiny。
  product_info_list.[N].resource_size
    integer    资源容量度量标识。
  product_info_list.[N].usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下：
    - Duration：云服务器
    - flow：流量
  product_info_list.[N].usage_value
    number    使用量值，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时。
  product_info_list.[N].usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时。
    - 4：小时
    - 10：GB
    - 11：MB
    - 13：Byte
    - 17：FLOW_GB
  product_info_list.[N].resource_size_measure_id
    integer    资源容量大小，例如购买的卷大小或带宽大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "product_info_list": [
    {
      "cloud_service_type": "hws.service.type.drs",
      "id": "78f3a9f1-3d8d-43f0-acc4-ee93f8a9d934",
      "resource_size": 1,
      "resource_spec_code": "drs.lg.dr",
      "resource_type": "hws.resource.type.drs.vm",
      "usage_factor": "Duration",
      "usage_measure_id": 4,
      "usage_value": 1
    },
    {
      "cloud_service_type": "hws.service.type.drs",
      "id": "f52a74ce-5b11-4c5b-b365-488d9fc38882",
      "resource_size": 1,
      "resource_spec_code": "drs.flow.free",
      "resource_type": "hws.resource.type.drs.flow",
      "usage_factor": "flow",
      "usage_measure_id": 17,
      "usage_value": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
