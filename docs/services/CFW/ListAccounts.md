# ListAccounts

查询账号列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/multi-account/accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**：
    查询返回记录的数量限制
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量，表示查询该偏移量后面的记录
    **约束限制**：
    不涉及
    **取值范围**：
    0 - 1024
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ListAccounts --cli-profile=profileName --project_id=value --fw_instance_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    数量限制
    **取值范围**：
    不涉及
  data.offset
    integer    **参数解释**：
    偏移量
    **取值范围**：
    不涉及
  data.records.[N].account_id
    string    **参数解释**：
    账号ID
    **取值范围**：
    不涉及
  data.records.[N].account_name
    string    **参数解释**：
    账号名称
    **取值范围**：
    不涉及
  data.records.[N].eip_count_protected
    integer    **参数解释**：
    防护的EIP数量
    **取值范围**：
    不涉及
  data.records.[N].eip_count_total
    integer    **参数解释**：
    EIP总数
    **取值范围**：
    不涉及
  data.records.[N].eip_count_unprotected
    integer    **参数解释**：
    未开启防护的EIP数量
    **取值范围**：
    不涉及
  data.records.[N].organization_id
    string    **参数解释**：
    组织ID
    **取值范围**：
    不涉及
  data.records.[N].project_id
    string    **参数解释**：
    项目ID
    **取值范围**：
    不涉及
  data.records.[N].project_name
    string    **参数解释**：
    项目名称
    **取值范围**：
    不涉及
  data.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "account_id": "09bb24e6f280d23d0f9fc0104b901480",
        "account_name": "SCC_CNFW_c00617156",
        "eip_count_protected": 0,
        "eip_count_total": 36,
        "eip_count_unprotected": 36,
        "organization_id": "o-r0b4bh2jcr1ke7yn70uhwlp5d0ktwisb",
        "project_id": "09bb24e6fe80d23d2fa2c010b53b418c",
        "project_name": "cn-north-7"
      }
    ],
    "total": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
