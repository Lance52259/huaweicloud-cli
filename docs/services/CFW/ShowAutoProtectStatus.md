# ShowAutoProtectStatus

获取EIP自动防护状态信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eip/auto-protect-status/{{object_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --object_id
    required    string    path    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

```bash
hcloud CFW ShowAutoProtectStatus --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.available_eip_count
    integer    可防护eip数量
  data.beyond_max_count
    boolean    是否超出eip数量限制
  data.eip_protected_self
    integer    已防护eip数量
  data.eip_total
    integer    eip总数
  data.eip_un_protected
    integer    未防护eip数量
  data.object_id
    string    防护对象id
  data.status
    integer    是否开启新增eip自动防护，1；是，0：否
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "available_eip_count": 50,
    "beyond_max_count": false,
    "eip_protected_self": 15,
    "eip_total": 24,
    "eip_un_protected": 9,
    "object_id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e",
    "status": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
