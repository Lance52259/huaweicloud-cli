# CreateCbh

创建云堡垒机实例。（创建云堡垒机实例订单前，先调用此接口）

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cbs/instance/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server.availability_zone
    required    string    body    创建云堡垒机所在的可用区，需要指定可用区名称。
    可参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取
  --server.bastion_type
    required    string    body    堡垒机实例类型，填写“OEM”即可。
  --server.flavor_ref
    required    string    body    待创建云堡垒机规格ID，例如：
    - cbh.basic.50
    - cbh.enhance.50
    已上线的规格请参见《云堡垒机产品介绍》的[服务版本差异](https://support.huaweicloud.com/productdesc-cbh/cbh_01_0010.html)章节。
  --server.hx_password
    required    string    body    堡垒机实例前端登录密码。密码规则：8-32位,不能包含amdin或nidma及其大写形式,必须包含大小写数字特殊字符四种类型中的三种。
  --server.instance_name
    required    string    body    云堡垒机实例名称，取值范围：
    - 只能由中文字符、英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
    例如：CBH-6b8e
  --server.nics.[N].subnet_id
    required    string    body    子网ID，字母数字下划线连接符组成。
  --server.region
    required    string    body    云服务所在局点ID。
  --server.security_groups.[N].id
    required    string    body    云堡垒机实例安全组ID，字母数字下划线连接符组成。
  --server.vpc_id
    required    string    body    待创建云服务器所属虚拟私有云（简称VPC），需要指定已创建VPC的ID，UUID格式。
    VPC的ID可以从控制台或者参考《虚拟私有云接口参考》的“查询VPC”章节获取。
    例如：03211ecf-697e-4306-a7a0-6e939bf948de
  --server.comment
    optional    string    body    云堡垒机实例描述信息。
  --server.enterprise_project_id
    optional    string    body    企业项目ID，不填默认为0。
  --server.ipv6_enable
    optional    boolean    body    是否支持IPV6，不填默认为false。
  --server.nics.[N].ip_address
    optional    string    body    IPV4地址。
  --server.public_ip.id
    optional    string    body    已分配的弹性IP和EIP只能有一个。
  --server.public_ip.public_eip
    optional    string    body    已分配的弹性IP的地址Address。
  --server.slave_availability_zone
    optional    string    body    创建云堡垒机所在的备机可用区，需要指定备机可用区名称。(当前字段未启用,填写默认值null)
    可参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取
```

## 请求示例

1. 执行 `hcloud CBH CreateCbh/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH CreateCbh/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server": {
      "availability_zone": "value",
      "bastion_type": "value",
      "comment": "value",
      "enterprise_project_id": "value",
      "flavor_ref": "value",
      "hx_password": "value",
      "instance_name": "value",
      "ipv6_enable": true,
      "nics": [
        {
          "ip_address": "value",
          "subnet_id": "value"
        }
      ],
      "public_ip": {
        "id": "value",
        "public_eip": "value"
      },
      "region": "value",
      "security_groups": [
        {
          "id": "value"
        }
      ],
      "slave_availability_zone": "value",
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBH CreateCbh/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_key
    integer    云堡垒机实例key。
  slave_instance_key
    integer    云堡垒机备机实例key。（当前字段未启用，返回默认值null）
  request_info
    integer    返回创建云堡垒机实例信息。
  job_id
    integer    job任务ID。（当前字段未启用，返回默认值null）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_key": "4730",
  "jobId": null,
  "request_info": "success",
  "slaveInstanceKey": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
