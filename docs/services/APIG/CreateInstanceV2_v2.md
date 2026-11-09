# CreateInstanceV2

创建按需专享版实例

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --available_zone_ids.[N]
    optional    array<string>    body    可用区列表。
    
    可用区指在同一地域下，电力、网络隔离的物理区域，可用区之内内网互通，不同可用区之间物理隔离。选择多个AZ部署可以有效提升可靠性。
    
    获取方法：通过文档中实例管理的可用区列表接口查询。
  --bandwidth_charging_mode
    optional    string    body    出公网带宽计费类型，实例需要开启出公网功能时需要填写：
    - bandwidth：按带宽计费
    - [traffic：按流量计费](tag:hws_test)
  --bandwidth_size
    optional    integer    body    出公网带宽
    
    实例需要开启出公网功能时需要填写，绑定后使用者可以利用该出口访问公网上的互联网资源
  --description
    optional    string    body    实例描述。支持除>和<以外的字符，长度为0~255。
  --eip_id
    optional    string    body    弹性公网IP ID。
    
    实例需要开启公网访问，且loadbalancer_provider为lvs时需要填写，绑定后使用者可以通过该入口从公网访问APIG实例中的API等资源
    
    获取方法：在虚拟私有云服务的控制台界面，进入弹性公网IP的详情页面查找弹性公网IP ID。
  --enterprise_project_id
    optional    string    body    企业项目ID，企业账号必填。
    
    获取方法如下：
    - 方法1：在企业项目管理界面，进入项目管理详情页面查找项目ID。
    - 方法2：通过企业项目管理的API接口查询，具体方法请参见《企业管理API参考》的“查询企业项目列表”章节。
  --ingress_bandwidth_charging_mode
    optional    string    body    入公网带宽计费类型，实例需要开启入公网功能，且loadbalancer_provider为elb时需要填写：
    - bandwidth：按带宽计费
    - [traffic：按流量计费](tag:hws_test)
  --ingress_bandwidth_size
    optional    integer    body    入公网带宽
    
    实例需要开启入公网功能，且loadbalancer_provider为elb时需要填写，绑定后使用者可以通过该入口从公网访问APIG实例中的API等资源
  --instance_id
    optional    string    body    实例编号，不填写自动生成
  --instance_name
    optional    string    body    实例名称。
    
    中英文字符开头，只能由中英文字符、数字、中划线、下划线组成，长度为3~64。
    
    > 中文字符必须为UTF-8或者unicode编码。
  --ipv6_enable
    optional    boolean    body    公网访问是否支持IPv6。
    
    当前仅部分region部分可用区支持IPv6
  --loadbalancer_provider
    optional    string    body    实例使用的负载均衡器类型
    - 该字段废弃，由Region支持的负载均衡模式决定使用elb还是lvs，详情参考产品介绍下的约束与限制。
    - lvs Linux虚拟服务器
    - elb 弹性负载均衡，elb仅部分region支持
  --maintain_begin
    optional    string    body    维护时间窗开始时间。时间格式为 xx:00:00，xx取值为02,06,10,14,18,22。
    
    在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次。
  --maintain_end
    optional    string    body    维护时间窗结束时间。时间格式为 xx:00:00，与维护时间窗开始时间相差4个小时。
    
    在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次。
  --security_group_id
    optional    string    body    指定实例所属的安全组。
    
    获取方法如下：
    - 方法1：在虚拟私有云服务的控制台界面，进入安全组的详情页面查找安全组ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询安全组列表”章节。
  --spec_id
    optional    string    body    实例规格：
    - BASIC：基础版实例
    - PROFESSIONAL：专业版实例
    - ENTERPRISE：企业版实例
    - PLATINUM：铂金版实例
    - BASIC_IPV6：基础版IPV6实例
    - PROFESSIONAL_IPV6：专业版IPV6实例
    - ENTERPRISE_IPV6：企业版IPV6实例
    - PLATINUM_IPV6：铂金版IPV6实例
    - PLATINUM_X2：铂金版 x2实例
    - PLATINUM_X3：铂金版 x3实例
    - PLATINUM_X4：铂金版 x4实例
    - PLATINUM_X5：铂金版 x5实例
    - PLATINUM_X6：铂金版 x6实例
    - PLATINUM_X7：铂金版 x7实例
    - PLATINUM_X8：铂金版 x8实例
    
    当前仅部分region支持铂金版 x2、铂金版 x3、铂金版 x4、铂金版 x5、铂金版 x6、铂金版 x7、铂金版 x8
  --subnet_id
    optional    string    body    子网的网络ID。
    
    获取方法如下：
    - 方法1：在虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询子网列表”章节。
  --tags.[N].key
    optional    string    body    键。
    
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @；
    \_sys\_开头属于系统标签，租户不能输入
  --tags.[N].value
    optional    string    body    值。
    
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
  --vpc_id
    optional    string    body    虚拟私有云ID。
    
    获取方法如下：
      - 方法1：在虚拟私有云服务的控制台界面，进入虚拟私有云的详情页面查找VPC ID。
      - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询VPC列表”章节。
  --vpcep_service_name
    optional    string    body    终端节点服务的名称。
    
    支持英文、数字、中划线、下划线，0~16个字符。
    
    如果您不填写该参数，系统生成的终端节点服务的名称为{region}.apig.{service_id}。
    如果您填写该参数，系统生成的终端节点服务的名称为{region}.{vpcep_service_name}.{service_id}。
    实例创建完成后，可以在实例管理->终端节点管理页面修改该名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateInstanceV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateInstanceV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "available_zone_ids": [
      {}
    ],
    "bandwidth_charging_mode": "bandwidth",
    "bandwidth_size": 0,
    "description": "string",
    "eip_id": "41f961ab-2bdd-4ca7-9b59-cfc4fcef10c9",
    "enterprise_project_id": "string",
    "ingress_bandwidth_charging_mode": "bandwidth",
    "ingress_bandwidth_size": 0,
    "instance_id": "string",
    "instance_name": "string",
    "ipv6_enable": true,
    "loadbalancer_provider": "elb",
    "maintain_begin": "string",
    "maintain_end": "string",
    "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
    "spec_id": "BASIC",
    "subnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "0402ea19-5457-4032-9d1b-eb48b98f6c66",
    "vpcep_service_name": "apig_vpcep1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateInstanceV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance_id
    string    实例ID
  message
    string    创建实例任务信息
  job_id
    string    任务编号
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance_id": "6a7d71827fd54572b1f31aa9548fcc81",
  "job_id": "JOB-edbac2355fb7433e98f173ea2e452e2d",
  "message": "JOB_ASSIGNED_FOR_PROVISIONING_0003I:The job JOB-bdb370eb6f4c4c73b61b95a9da38beb5 has been assigned to the instance 6a7d71827fd54572b1f31aa9548fcc81 for running provisioning."
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[maintainBegin]"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIC.7301",
  "error_msg": "Instance spec not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
