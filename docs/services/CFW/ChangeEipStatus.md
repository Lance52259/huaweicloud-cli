# ChangeEipStatus

开启关闭EIP，客户购买EIP后首次开启EIP防护前需使用ListEips同步EIP资产，sync字段设置为1。

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eip/protect`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --object_id
    required    string    body    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为0的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --status
    required    integer    body    EIP切换的状态，0表示防护中，1表示未防护
  --ip_infos.[N].id
    optional    string    body    弹性公网IP ID，可通过调用弹性IP列表查询接口获得，通过返回值中的data.records.id（.表示各对象之间层级的区分）获得。
  --ip_infos.[N].public_ip
    optional    string    body    弹性公网IP IPv4地址，可通过调用弹性IP列表查询接口获得，通过返回值中的data.records.public_ip（.表示各对象之间层级的区分）获得。
  --ip_infos.[N].public_ipv6
    optional    string    body    弹性公网IP IPv6地址，可通过调用弹性IP列表查询接口获得，通过返回值中的data.records.public_ipv6（.表示各对象之间层级的区分）获得。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW ChangeEipStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ChangeEipStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ip_infos": [
      {
        "id": "string",
        "public_ip": "string",
        "public_ipv6": "string"
      }
    ],
    "object_id": "string",
    "status": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW ChangeEipStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.object_id
    string    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为0的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
  data.fail_eip_id_list.[N]
    array<string>    修改eip防护状态失败状态列表，状态包括成功“successful”，失败“fail”
  data.fail_eip_list.[N].id
    string    修改状态失败的eipId。
  data.fail_eip_list.[N].error_message
    string    修改状态失败的错误码。
  data.id
    string    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "fail_eip_id_list": [],
    "fail_eip_list": [],
    "id": "b0a2dacc-3886-4805-838e-281653d3cd1f",
    "object_id": "ae42418e-f077-41a0-9d3b-5b2f5ad9102b"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
