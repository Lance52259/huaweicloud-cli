# ListInstances

用户可以调用此接口查询设备接入实例列表。


- 云服务：IoTDM（IoTDM）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/iotda-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_type
    optional    string    query    **参数说明**：实例类型。
    **取值范围**：
    - standard：标准版实例
    - enterprise：企业版实例
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-500的整数，默认为500。
  --marker
    optional    string    query    上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --name
    optional    string    query    **参数说明**：设备接入实例名称，匹配规则为模糊匹配。
    **取值范围**：由中文字符，英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。 - 限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。 取值范围：0-500的整数，默认为0。
```

## 请求示例

1. 执行 `hcloud IoTDM ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDM ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_type": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTDM ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：设备接入实例的总数。
  marker
    string    **参数说明**：本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
  instances.[N].instance_type
    string    **参数说明**：实例类型。
    **取值范围**：
    - standard：标准版实例
    - enterprise：企业版实例
  instances.[N].instance_id
    string    **参数说明**：实例ID。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  instances.[N].name
    string    **参数说明**：实例名称
    **取值范围**：由中文字符，英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
  instances.[N].charge_mode
    string    **参数说明**：实例的付费方式。
    **取值范围**：
    - prePaid：包年/包月
    - postPaid：按需计费
  instances.[N].flavor.type
    string    **参数说明**：待创建设备接入实例的规格名称。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)中的规格编码。
  instances.[N].flavor.size
    integer    **参数说明**：待创建设备接入标准版实例的单元数量。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。当instance_type是standard时，该参数必填。
  instances.[N].status
    string    **参数说明**：实例状态。
    **取值范围**：
    - CREATING：实例正在创建
    - ACTIVE：实例正常
    - FROZEN：实例冻结
    - TRADING: 实例正在进行交易
    - MODIFYING：实例正在变更规格
    - MODIFY_FAILED: 实例变更失败
    - FAILED：实例创建失败
  instances.[N].create_time
    string    **参数说明**：实例的创建时间。时间格式例如：2023-01-28T06:57:52Z。
  instances.[N].update_time
    string    **参数说明**：实例的最近一次更新的时间。时间格式例如：2023-01-28T06:57:52Z。
  instances.[N].enterprise_project_id
    string    **参数说明**：企业项目Id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "instances": [
    {
      "charge_mode": "prePaid",
      "create_time": "2023-01-28T06:57:52Z",
      "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
      "flavor": {
        "size": 1,
        "type": "iotda.standard.s1"
      },
      "instance_id": "8561675c-d8a3-4956-9884-9cf9cbdd3134",
      "instance_type": "standard",
      "name": "iotda_instance",
      "status": "ACTIVE",
      "update_time": "2023-01-28T06:57:52Z"
    }
  ],
  "marker": 1805431584415871305
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
