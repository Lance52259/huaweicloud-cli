# UpdateDnsServers

更新DNS服务器列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/dns/servers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CFW UpdateDnsServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateDnsServers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dns_server": [
      {
        "is_applied": 1,
        "is_customized": 0,
        "server_ip": "8.8.8.8"
      }
    ],
    "health_check_domain_name": "string"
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
hcloud CFW UpdateDnsServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
