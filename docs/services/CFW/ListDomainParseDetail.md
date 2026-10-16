# ListDomainParseDetail

测试域名有效性

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/domain/parse/{{domain_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_name
    required    string    path    **参数解释**：
    域名
    **约束限制**：
    域名格式，如www.example.com
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --address_type
    optional    integer    query    参数解释：
    IP地址的互联网协议类型，用于指定IP地址的互联网协议，由客户指定
    约束限制：
    不涉及
    取值范围：
    0：IPv4
    1：IPv6
    默认取值：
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
  --fw_instance_id
    optional    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListDomainParseDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListDomainParseDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_name": "value",
    "project_id": "value"
  },
  "query": {
    "address_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW ListDomainParseDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<string>    **参数解释**：
    域名解析IP列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "192.168.88.85",
    "192.168.88.50",
    "192.168.88.22",
    "192.168.88.87",
    "192.168.88.86",
    "192.168.5.1",
    "192.168.88.88",
    "192.168.88.90",
    "192.168.88.83",
    "192.168.88.84"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00109004",
  "error_msg": "HTTP请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
