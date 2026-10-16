# ListEipCount

查询EIP数量

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eip-count/{{object_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --object_id
    required    string    path    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为0的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
```

## 请求示例

```bash
hcloud CFW ListEipCount --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.eip_total
    integer    总体EIP数
  data.eip_protected
    integer    该账号下所有墙防护EIP总数量
  data.eip_protected_self
    integer    当前防火墙防护EIP数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"data\": {\n    \"eip_protected\": 1,\n    \"eip_protected_self\": 4,\n    \"eip_total\": 5,\n  }\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200005",
  "error_msg": "操作内容不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
