# ListIpsWhitelists

查询IPS白名单列表详情

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**： 
    每页大小 
    **约束限制**： 
    不涉及 
    **取值范围**： 
    不涉及 
    **默认取值**： 
    不涉及
  --offset
    required    integer    query    **参数解释**： 
    偏移量 
    **约束限制**： 
    不涉及 
    **取值范围**： 
    不涉及 
    **默认取值**： 
    不涉及
  --dest_address
    optional    string    query    **参数解释**： 
    目的地址 
    **约束限制**： 
    不涉及 
    **取值范围**： 
    不涉及 
    **默认取值**： 
    不涉及
  --name
    optional    string    query    **参数解释**： 
    白名单名称 
    **约束限制**： 
    不涉及 
    **取值范围**：
    不涉及 
    **默认取值**： 
    不涉及
  --source_address
    optional    string    query    **参数解释**：
    白名单源地址
    **约束限制**：
    不涉及 
    **取值范围**：
    不涉及 
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListIpsWhitelists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListIpsWhitelists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dest_address": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "source_address": "value"
  }
}
```

```bash
hcloud CFW ListIpsWhitelists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**： 
    每页数量
    **取值范围**：
    不涉及
  data.offset
    integer    **参数解释**： 
    偏移量
    **取值范围**：
    不涉及
  data.total
    integer    **参数解释**： 
    总数
    **取值范围**：
    不涉及
  data.records.[N].source_address
    string    **参数解释**：
    白名单源地址
    **取值范围**：
    不涉及
  data.records.[N].dest_address
    string    **参数解释**： 
    目的地址 
    **取值范围**： 
    不涉及
  data.records.[N].name
    string    **参数解释**： 
    白名单名称 
    **取值范围**：
    不涉及
  data.records.[N].list_id
    string    **参数解释**： 
    IPS白名单ID 
    **取值范围**：
    不涉及
  data.records.[N].effective_scopes.[N]
    array<string>    **参数解释**： 
    生效范围：NAT EIP VPC HCS场景中还有VGW信息 
    **取值范围**：
    不涉及
  data.records.[N].ips_id
    string    **参数解释**： 
    生效范围：IPS规则ID，all代表所有IPS
    **取值范围**：
    不涉及
  data.records.[N].ip_version
    integer    **参数解释**： 
    IP类型
    **取值范围**： 
    4：表示IP类型为IPv4
    6：表示IP类型为IPv6
  data.records.[N].description
    string    **参数解释**： 
    白名单描述
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 1024,
    "offset": 0,
    "records": [
      {
        "dest_address": "0.0.0.0/0",
        "effective_scopes": [
          "EIP"
        ],
        "ip_version": 4,
        "list_id": "76fad07b-8304-486f-b802-943be05a3122",
        "name": "test-001",
        "source_address": "0.0.0.0/0"
      },
      {
        "dest_address": "8.8.8.0/32",
        "effective_scopes": [
          "EIP"
        ],
        "ip_version": 4,
        "list_id": "4bf99009-e595-4cd4-bde1-e88c18861ec5",
        "name": "test-002",
        "source_address": "8.8.8.0/32"
      }
    ],
    "total": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
