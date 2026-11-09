# ListInstancesBatch

根据分批策略获取分批结果，只支持自动分批：
规则如下：
1.单个批次的所有实例必须属于同一个区域；
     * 2.单个批次的所有实例必须属于同一个可用区；
     * 3.单个批次的所有实例必须属于同一个应用；
     * 4.单个批次内同一分组下的实例不超过50%（除分组下仅以一个实例的情况外）；
     * 5.前三批每批节点数量不超过10。
     * 6.每批次实例数量不超过10。

   总机器数量为200。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/instances/batches`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文。
  --x-project-id
    optional    string    header    项目ID。
  --x-user-profile
    optional    string    header    IAM5.0用户信息。
  --batch_strategy
    required    string    body    分批策略：只支持自动分批
  --target_instances.[N].provider
    required    string    body    资源提供者：ECS。单个脚本工单， 每个实例的provider是一致的
  --target_instances.[N].region_id
    required    string    body    机器所属region的ID
  --target_instances.[N].resource_id
    required    string    body    实例唯一id
  --target_instances.[N].type
    required    string    body    资源提供者下资源类型，不传默认为CLOUDSERVER
    CLOUDSERVER:CLOUDSERVER类型
  --target_instances.[N].agent_sn
    optional    string    body    agent纳管id。该参数即将废弃，请勿使用。
  --target_instances.[N].agent_status
    optional    string    body    agent纳管状态。该参数即将废弃，请勿使用。
  --target_instances.[N].custom_attributes.[N].key
    optional    string    body    自定义属性key
  --target_instances.[N].custom_attributes.[N].value
    optional    string    body    自定义属性的value
  --target_instances.[N].properties.application
    optional    string    body    CMDB应用，CMDB应用视图才有值。类似管理面的云服务
  --target_instances.[N].properties.fixed_ip
    optional    string    body    内网ip
    未校验：
    格式，长度
  --target_instances.[N].properties.floating_ip
    optional    string    body    弹性公网ip
    未校验：
    格式，长度
  --target_instances.[N].properties.group
    optional    string    body    CMDB分组，CMDB应用视图才有值。类似管理面的schema
  --target_instances.[N].properties.host_name
    optional    string    body    主机名
    未校验：长度
  --target_instances.[N].properties.project_id
    optional    string    body    实例的 project_id
    
    需要消费，建议必填
    未校验长度
  --target_instances.[N].properties.region_id
    optional    string    body    区域
    未校验：
    长度
  --target_instances.[N].properties.zone_id
    optional    string    body    可用区
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListInstancesBatch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListInstancesBatch --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "batch_strategy": "AUTO_BATCH",
    "target_instances": [
      {
        "agent_sn": "7aec98ca0edd45bc8145005c1892cb3a",
        "agent_status": "ONLINE",
        "custom_attributes": [
          {
            "key": "1kkkkkk",
            "value": "1lhkjh"
          }
        ],
        "properties": {
          "application": "string",
          "fixed_ip": "192.168.0.163",
          "floating_ip": "1.1.1.1",
          "group": "string",
          "host_name": "coc-cdr001-0002",
          "project_id": "1076d5e8a93f4fd383ad8b40498fcf7d",
          "region_id": "cn-north-7",
          "zone_id": "cn-north-7a"
        },
        "provider": "string",
        "region_id": "string",
        "resource_id": "66006c8e-dc6b-45bb-a65b-6f8a3700392f",
        "type": "CLOUDSERVER"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListInstancesBatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].batch_index
    integer    批次Id
  data.[N].target_instances.[N].resource_id
    string    实例唯一id
  data.[N].target_instances.[N].provider
    string    资源提供者：ECS。单个脚本工单， 每个实例的provider是一致的
  data.[N].target_instances.[N].region_id
    string    机器所属region的ID
  data.[N].target_instances.[N].type
    string    资源提供者下资源类型，不传默认为CLOUDSERVER
    CLOUDSERVER:CLOUDSERVER类型
  data.[N].target_instances.[N].custom_attributes.[N].key
    string    自定义属性key
  data.[N].target_instances.[N].custom_attributes.[N].value
    string    自定义属性的value
  data.[N].target_instances.[N].agent_sn
    string    agent纳管id。该参数即将废弃，请勿使用。
  data.[N].target_instances.[N].agent_status
    string    agent纳管状态。该参数即将废弃，请勿使用。
  data.[N].target_instances.[N].properties.host_name
    string    主机名
    未校验：长度
  data.[N].target_instances.[N].properties.fixed_ip
    string    内网ip
    未校验：
    格式，长度
  data.[N].target_instances.[N].properties.floating_ip
    string    弹性公网ip
    未校验：
    格式，长度
  data.[N].target_instances.[N].properties.region_id
    string    区域
    未校验：
    长度
  data.[N].target_instances.[N].properties.zone_id
    string    可用区
  data.[N].target_instances.[N].properties.application
    string    CMDB应用，CMDB应用视图才有值。类似管理面的云服务
  data.[N].target_instances.[N].properties.group
    string    CMDB分组，CMDB应用视图才有值。类似管理面的schema
  data.[N].target_instances.[N].properties.project_id
    string    实例的 project_id
    
    需要消费，建议必填
    未校验长度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "batch_index": 1,
      "target_instances": [
        {
          "agent_sn": "7aec98ca0edd45bc8145005c1892cb3a",
          "agent_status": "ONLINE",
          "custom_attributes": [
            {
              "key": "1kkkkkk",
              "value": "1lhkjh"
            }
          ],
          "properties": {
            "application": "string",
            "fixed_ip": "192.168.0.163",
            "floating_ip": "1.1.1.1",
            "group": "string",
            "host_name": "coc-cdr001-0002",
            "project_id": "1076d5e8a93f4fd383ad8b40498fcf7d",
            "region_id": "cn-north-7",
            "zone_id": "cn-north-7a"
          },
          "provider": "string",
          "region_id": "string",
          "resource_id": "66006c8e-dc6b-45bb-a65b-6f8a3700392f",
          "type": "CLOUDSERVER"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
