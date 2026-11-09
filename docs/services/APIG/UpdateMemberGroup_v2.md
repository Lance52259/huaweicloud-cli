# UpdateMemberGroup

更新指定VPC通道后端服务器组。当负载通道为nacos微服务类型时，不支持修改服务器组权重。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/member-groups/{{member_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --member_group_id
    required    string    path    VPC通道后端服务器组编号
  --vpc_channel_id
    required    string    path    VPC通道的编号
  --member_group_name
    required    string    body    VPC通道后端服务器组名称。支持汉字、英文、数字、下划线、中划线、点，且只能以英文和汉字开头，3-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --dict_code
    optional    string    body    VPC通道后端服务器组的字典编码
    
    支持英文，数字，特殊字符（-_.）
    
    暂不支持
  --member_group_remark
    optional    string    body    VPC通道后端服务器组描述。
  --member_group_weight
    optional    integer    body    VPC通道后端服务器组权重值。
    
    当前服务器组存在服务器且此权重值存在时，自动使用此权重值分配权重。
  --microservice_labels.[N].label_name
    optional    string    body    标签名称。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  --microservice_labels.[N].label_value
    optional    string    body    标签值。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  --microservice_port
    optional    integer    body    VPC通道后端服务器组的端口号，仅VPC通道类型为微服务时支持。端口号为0时后端服务器组下的所有地址沿用原来负载端口继承逻辑。
  --microservice_version
    optional    string    body    VPC通道后端服务器组的版本，仅VPC通道类型为微服务时支持。
  --reference_vpc_channel_id
    optional    string    body    引用的负载通道编号，仅VPC通道类型为引用类型（vpc_channel_type=reference）时支持。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG UpdateMemberGroup/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateMemberGroup/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dict_code": "string",
    "member_group_name": "string",
    "member_group_remark": "string",
    "member_group_weight": 0,
    "microservice_labels": [
      {
        "label_name": "clusterid",
        "label_value": "c429700c-5dc4-482a-9c0e-99f6c0635113"
      }
    ],
    "microservice_port": 80,
    "microservice_version": "string",
    "reference_vpc_channel_id": "string"
  },
  "path": {
    "instance_id": "value",
    "member_group_id": "value",
    "project_id": "value",
    "vpc_channel_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG UpdateMemberGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  member_group_name
    string    VPC通道后端服务器组名称。支持汉字、英文、数字、下划线、中划线、点，且只能以英文和汉字开头，3-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  member_group_remark
    string    VPC通道后端服务器组描述。
  member_group_weight
    integer    VPC通道后端服务器组权重值。
    
    当前服务器组存在服务器且此权重值存在时，自动使用此权重值分配权重。
  dict_code
    string    VPC通道后端服务器组的字典编码
    
    支持英文，数字，特殊字符（-_.）
    
    暂不支持
  microservice_version
    string    VPC通道后端服务器组的版本，仅VPC通道类型为微服务时支持。
  microservice_port
    integer    VPC通道后端服务器组的端口号，仅VPC通道类型为微服务时支持。端口号为0时后端服务器组下的所有地址沿用原来负载端口继承逻辑。
  microservice_labels.[N].label_name
    string    标签名称。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  microservice_labels.[N].label_value
    string    标签值。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  reference_vpc_channel_id
    string    引用的负载通道编号，仅VPC通道类型为引用类型（vpc_channel_type=reference）时支持。
  member_group_id
    string    VPC通道后端服务器组编号
  create_time
    string    VPC通道后端服务器组创建时间
  update_time
    string    VPC通道后端服务器组更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-07-23T07:24:33Z",
  "member_group_id": "105c6902457144a4820dff8b1ad63331",
  "member_group_name": "vpc_member_group",
  "member_group_remark": "",
  "member_group_weight": 10,
  "microservice_labels": [],
  "microservice_port": 0,
  "microservice_version": "",
  "update_time": "2020-07-23T07:24:33Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified, parameter name:members"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3023",
  "error_msg": "The VPC channel does not exist,id:56a7d7358e1b42459c9d730d65b14e59"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
