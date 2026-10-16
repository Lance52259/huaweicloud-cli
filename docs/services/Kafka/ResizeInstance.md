# ResizeInstance

实例扩容。[当前通过调用API，只支持按需实例进行实例扩容。](tag:hws,hws_hk,ctc,cmcc,hws_eu)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/extend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --new_broker_num
    optional    integer    body    扩容后集群节点数。
  --new_product_id
    optional    string    body    新规格变更后的产品ID。
    涉及垂直扩容场景，需指定该项。
    产品ID可以从[查询产品规格列表](ListEngineProducts.xml)获取。
  --new_spec_code
    optional    string    body    规格变更后的规格ID。
    若只扩展磁盘大小，则规格ID保持和原实例不变。
  --new_storage_space
    optional    integer    body    规格变更后的消息存储空间，单位：GB。
    磁盘容量仅支持设置为100的整数倍。若扩展实例基准带宽，则new_storage_space不能低于基准带宽规定的最小磁盘大小。
  --oper_type
    optional    string    body    扩容类型，
    新规格支持扩容类型："horizontal"、"vertical"、"node"、"storage"四种类型。
  --publicip_id
    optional    string    body    实例绑定的弹性IP地址的ID。[获取方法：参考[[《弹性公网IP API参考》](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[《弹性公网IP API参考》](https://support.huaweicloud.com/intl/zh-cn/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[《弹性公网IP API参考》](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[《弹性公网IP API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询弹性公网IP列表”接口，从响应体中获取弹性公网IP的ID。](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    以英文逗号隔开多个弹性IP地址的ID。
    如果开启了公网再进行扩容，需要填写此参数。
  --second_tenant_subnet_id
    optional    string    body    实例扩容时新节点使用备用子网的id。
    
    当实例扩容使用备用子网，则传入此值。
    
    需要联系客服添加白名单才能传入此值。
  --tenant_ips.[N]
    optional    array<string>    body    内网ip地址。
```

## 请求示例

1. 执行 `hcloud Kafka ResizeInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ResizeInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "new_broker_num": 1,
    "new_product_id": "value",
    "new_spec_code": "value",
    "new_storage_space": 1,
    "oper_type": "value",
    "publicip_id": "value",
    "second_tenant_subnet_id": "value",
    "tenant_ips": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    规格变更任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
