# CheckRomaInstanceListV2

获取符合条件的服务实例列表。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，大于等于0
  --status
    optional    string    query    实例状态
```

## 请求示例

```bash
hcloud ROMA CheckRomaInstanceListV2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    列表总数
  size
    integer    本页数量
  instances.[N].id
    string    实例ID
  instances.[N].name
    string    实例名称
  instances.[N].description
    string    实例描述
  instances.[N].flavor_id
    string    实例规格ID
  instances.[N].flavor_type
    string    实例规格类型
  instances.[N].cpu_arch
    string    CPU架构类型，取值如下： - x86_64: x86架构 - aarch64: arm架构
  instances.[N].vpc_id
    string    实例指定虚拟私有云ID
  instances.[N].subnet_id
    string    实例指定虚拟私有云子网ID
  instances.[N].security_group_id
    string    实例指定安全组ID
  instances.[N].publicip_enable
    boolean    是否开启公网访问，开启时publicip_id字段必填。
  instances.[N].publicip_id
    string    实例绑定的弹性公网地址ID
  instances.[N].publicip_address
    string    实例绑定的弹性公网地址
  instances.[N].status
    string    实例运行状态
  instances.[N].error_code
    string    错误码
  instances.[N].error_msg
    string    错误消息
  instances.[N].charge_type
    string    实例计费模式
  instances.[N].project_id
    string    租户项目ID
  instances.[N].create_time
    string    创建时间
  instances.[N].update_time
    string    更新时间
  instances.[N].maintain_begin
    string    运维开始时间
  instances.[N].maintain_end
    string    运维结束时间
  instances.[N].available_zone_ids.[N]
    array<string>    创实例使用的可用区列表
  instances.[N].enterprise_project_id
    string    实例所属企业项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "available_zone_ids": [
        "9f1c5806706d4c1fb0eb72f0a9b18c77"
      ],
      "charge_type": "prePaid",
      "cpu_arch": "x86_64",
      "create_time": "2019-12-06T06:49:04Z",
      "description": "",
      "enterprise_project_id": "0",
      "error_code": "string",
      "error_msg": "string",
      "flavor_id": "00400-30101-0--0",
      "flavor_type": "basic",
      "id": "e34610ca-0a37-4f04-8856-4101b08cc5e2",
      "maintain_begin": "22:00:00",
      "maintain_end": "02:00:00",
      "name": "roma-test",
      "project_id": "106506b9a92342df9a5025fc12351cfc",
      "publicip_address": "139.9.140.164",
      "publicip_enable": true,
      "publicip_id": "55a6ef1b-498d-42fb-bbc7-d01ba1652bfc",
      "security_group_id": "56275464-d5f1-417d-a73b-92ee479e91e2",
      "status": "RUNNING",
      "subnet_id": "8e2ee0d5-0f1d-4067-965f-caf00dd65529",
      "update_time": "2019-12-06T06:49:04Z",
      "vpc_id": "000c3783-a9c0-4ee4-ac44-93bfdfbf3340"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ROMA.00013000",
  "error_details": "some error details here",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ROMA.00012000",
  "error_details": "some error details here",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00012000",
  "error_details": "some error details here",
  "error_msg": "No permissions to request this method",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ROMA.00011000",
  "error_details": "some error details here",
  "error_msg": "System error",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
