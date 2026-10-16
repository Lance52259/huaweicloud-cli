# UpdateInstance

修改实例的名称和描述信息。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --description
    optional    string    body    实例的描述信息。
    
    长度不超过1024的字符串。[且字符串不能包含">"与"<"，字符串首字符不能为"=","+","-","@"的全角和半角字符。](tag:hcs)
    > \与"在json报文中属于特殊字符，如果参数值中需要显示\或者"字符，请在字符前增加转义字符\，比如\\\\或者\\\"。
  --enable_acl
    optional    boolean    body    ACL访问控制[（仅AMQP版本支持此参数）](tag:hws,hws_hk,hws_eu,srg)。
  --enable_publicip
    optional    boolean    body    RabbitMQ实例是否开启公网访问功能。
      - true：开启
      - false：不开启
  --enterprise_project_id
    optional    string    body    企业项目。
  --maintain_begin
    optional    string    body    维护时间窗开始时间，格式为HH:mm:ss。
      - 维护时间窗开始和结束时间必须为指定的时间段。
      - 开始时间必须为22:00:00、02:00:00、06:00:00、10:00:00、14:00:00和18:00:00。
      - 该参数不能单独为空，若该值为空，则结束时间也为空。系统分配一个默认开始时间02:00:00。
  --maintain_end
    optional    string    body    维护时间窗结束时间，格式为HH:mm:ss。
      - 维护时间窗开始和结束时间必须为指定的时间段。
      - 结束时间在开始时间基础上加四个小时，即当开始时间为22:00:00时，结束时间为02:00:00。
      - 该参数不能单独为空，若该值为空，则开始时间也为空。系统分配一个默认结束时间06:00:00。
  --name
    optional    string    body    实例名称。
    
    由英文字符开头，只能由英文字母、数字、中划线组成，长度为4~64的字符。
  --publicip_id
    optional    string    body    RabbitMQ实例绑定的弹性IP地址的id。
    
    如果开启了公网访问功能（即enable_publicip为true），该字段为必选。
    
    获取方法：参考[[《弹性公网IP API参考》](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[《弹性公网IP API参考》](https://support.huaweicloud.com/intl/zh-cn/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[《弹性公网IP API参考》](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[《弹性公网IP API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt)，调用“查询弹性公网IP列表”接口，从响应体中获取弹性公网IP的ID。
  --security_group_id
    optional    string    body    安全组ID。
    
    获取方法如下：参考[[《虚拟私有云 API参考》](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[《虚拟私有云 API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt)，调用“查询安全组列表”接口，从响应体中获取安全组ID。
```

## 请求示例

1. 执行 `hcloud RabbitMQ UpdateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ UpdateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enable_acl": true,
    "enable_publicip": true,
    "enterprise_project_id": "value",
    "maintain_begin": "value",
    "maintain_end": "value",
    "name": "value",
    "publicip_id": "value",
    "security_group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RabbitMQ UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
