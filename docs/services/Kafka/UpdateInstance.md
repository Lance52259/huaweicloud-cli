# UpdateInstance

修改实例信息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --description
    optional    string    body    实例的描述信息。
    
    长度不超过1024的字符串。[且字符串不能包含">"与"<"，字符串首字符不能为"=","+","-","@"的全角和半角字符。](tag:hcs,fcs)
    
    > \与"在json报文中属于特殊字符，如果参数值中需要显示\或者"字符，请在字符前增加转义字符\，比如\\或者\"。
  --enterprise_project_id
    optional    string    body    企业项目。
  --maintain_begin
    optional    string    body    维护时间窗开始时间，格式为HH:mm:ss。
  --maintain_end
    optional    string    body    维护时间窗结束时间，格式为HH:mm:ss。
  --name
    optional    string    body    实例名称。
    
    由英文字符开头，只能由英文字母、数字、中划线、下划线组成，长度为4~64的字符。
  --retention_policy
    optional    string    body    容量阈值策略。
    
    支持两种策略模式：
    - produce_reject: 生产受限
    - time_base: 自动删除
  --security_group_id
    optional    string    body    安全组ID。
    
    获取方法如下：参考[[《虚拟私有云 API参考》](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[《虚拟私有云 API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询安全组列表”接口，从响应体中获取安全组ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka UpdateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka UpdateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "enterprise_project_id": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "name": "string",
    "retention_policy": "produce_reject",
    "security_group_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
