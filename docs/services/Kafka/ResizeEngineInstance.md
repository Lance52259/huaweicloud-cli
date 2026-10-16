# ResizeEngineInstance

实例规格变更。[当前通过调用API，只支持按需实例进行实例扩容。](tag:hws,hws_hk,ctc,cmcc,hws_eu)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/extend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎。
  --instance_id
    required    string    path    实例ID。
  --oper_type
    required    string    body    变更类型。
    
    取值范围：
      - storage：存储空间扩容，代理数量不变。
    
      - horizontal：代理数量扩容，每个broker的存储空间不变。
    
      [- vertical：垂直扩容，broker的底层虚机规格变更，代理数量和存储空间不变。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,fcs,sbc,hk_sbc,hcs,ax,srg)
  --new_broker_num
    optional    integer    body    当oper_type参数为horizontal时，该参数有效。
    
    [取值范围：最多支持50个broker。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax)
  --new_product_id
    optional    string    body    垂直扩容时的新产品ID。
    
    当oper_type类型是vertical时，该参数才有效且必填。
    
    产品ID可以从[查询产品规格列表](ListEngineProducts.xml)获取。
  --new_storage_space
    optional    integer    body    扩容后的存储空间。注意：磁盘容量仅支持设置为100的整数倍。
    
    实例存储空间 = 代理数量 * 每个broker的存储空间。
    
    当oper_type类型是storage或horizontal时，该参数有效且必填。
    
      - 当oper_type类型是storage时，代理数量不变，每个broker存储空间最少扩容100GB。
    
      - 当oper_type类型是horizontal时，每个broker的存储空间不变。
  --publicip_id
    optional    string    body    实例绑定的弹性IP地址的ID。[获取方法：参考[[《弹性公网IP API参考》](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[《弹性公网IP API参考》](https://support.huaweicloud.com/intl/zh-cn/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[《弹性公网IP API参考》](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[《弹性公网IP API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询弹性公网IP列表”接口，从响应体中获取弹性公网IP的ID。](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    
    以英文逗号隔开多个弹性IP地址的ID。
    
    当oper_type类型是horizontal时，该参数必填。
  --second_tenant_subnet_id
    optional    string    body    实例扩容时新节点使用备用子网的id。
    
    当实例扩容使用备用子网，则传入此值。
    
    需要联系客服添加白名单才能传入此值。
  --tenant_ips.[N]
    optional    array<string>    body    指定的内网IP地址，仅支持指定IPv4。
    
    指定的IP数量只能小于等于新增节点数量。
    
    当指定IP小于节点数量时，未指定的节点随机分配内网IP地址。
```

## 请求示例

1. 执行 `hcloud Kafka ResizeEngineInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ResizeEngineInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "new_broker_num": 1,
    "new_product_id": "value",
    "new_storage_space": 1,
    "oper_type": "value",
    "publicip_id": "value",
    "second_tenant_subnet_id": "value",
    "tenant_ips": [
      {}
    ]
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka ResizeEngineInstance --cli-profile=profileName --cli-jsonInput=request.json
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
