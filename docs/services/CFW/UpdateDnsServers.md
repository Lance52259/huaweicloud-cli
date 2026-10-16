# UpdateDnsServers

更新DNS服务器列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/dns/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
  --dns_server.[N].is_applied
    required    integer    body    **参数解释**：
    是否应用
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：否
    - 1：是
    **默认取值**：
    不涉及
  --dns_server.[N].is_customized
    required    integer    body    **参数解释**：
    是否是用户自定义的dns服务器
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：否
    - 1：是
    **默认取值**：
    不涉及
  --dns_server.[N].server_ip
    required    string    body    **参数解释**：
    DNS服务器IP，可通过[查询DNS服务器列表接口](ListDnsServers.xml)查询获得，通过返回值中的data.server_ip（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --health_check_domain_name
    optional    string    body    **参数解释**：
    健康检查域名，可通过[查询DNS服务器列表接口](ListDnsServers.xml)查询获得，通过返回值中的data.health_check_domain_name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW UpdateDnsServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateDnsServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dns_server": [
      {
        "is_applied": 1,
        "is_customized": 1,
        "server_ip": "value"
      }
    ],
    "health_check_domain_name": "value"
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

```bash
hcloud CFW UpdateDnsServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<string>    **参数解释**：
    域名服务器列表
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "100.95.150.83",
    "114.114.114.114",
    "223.5.5.5",
    "223.6.6.6",
    "119.29.29.29",
    "8.8.8.8",
    "100.79.1.250",
    "100.79.1.240"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00109003",
  "error_msg": "{\"error_code\":\"00000012\"}"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
